// Package anthropic implements llm.Provider on top of the official
// anthropic-sdk-go client.
package anthropic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	sdk "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
)

// base64Encode wraps stdlib for readability at the call site.
func base64Encode(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// Config configures the Anthropic Provider.
type Config struct {
	APIKey    string
	BaseURL   string
	Model     string
	MaxTokens int64
}

// Provider is an llm.Provider backed by Anthropic's Claude API.
type Provider struct {
	client sdk.Client
	cfg    Config
}

// New constructs a Provider. APIKey is required; Model and MaxTokens
// fall back to sensible defaults.
func New(cfg Config) (*Provider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("anthropic: missing API key")
	}
	if cfg.Model == "" {
		cfg.Model = "claude-sonnet-4-6"
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 4096
	}
	opts := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &Provider{
		client: sdk.NewClient(opts...),
		cfg:    cfg,
	}, nil
}

// Name returns the provider's stable identifier.
func (p *Provider) Name() string { return "anthropic" }

// Complete runs a non-streaming completion.
func (p *Provider) Complete(ctx context.Context, req model.Request) (model.Response, error) {
	msgs, err := toSDKMessages(req.Messages)
	if err != nil {
		return model.Response{}, err
	}
	// Mark the requested leading window for the ephemeral prompt cache.
	// See docs/GAP_ANALYSIS_2026.md phase G. No-op when CacheableMessages
	// is 0 or exceeds len(msgs).
	applyCacheMarkers(msgs, req.CacheableMessages)

	params := sdk.MessageNewParams{
		Model:     p.cfg.Model,
		MaxTokens: p.cfg.MaxTokens,
		Messages:  msgs,
	}
	if req.System != "" {
		sys := sdk.TextBlockParam{Text: req.System}
		if req.CacheableMessages > 0 {
			// System prompt is stable across every turn of the daemon's
			// lifetime — 1-hour TTL amortises the cache-creation cost
			// over many completions.
			sys.CacheControl = cacheEphemeral1h
		}
		params.System = []sdk.TextBlockParam{sys}
	}
	if len(req.Tools) > 0 {
		params.Tools = toSDKTools(req.Tools, req.CacheableMessages > 0)
	}

	resp, err := p.client.Messages.New(ctx, params)
	if err != nil {
		return model.Response{}, wrapAPIError("anthropic: complete", err)
	}

	assistant, err := fromSDKResponse(resp)
	if err != nil {
		return model.Response{}, err
	}

	usage := model.Usage{
		InputTokens:              int(resp.Usage.InputTokens),
		OutputTokens:             int(resp.Usage.OutputTokens),
		CacheCreationInputTokens: int(resp.Usage.CacheCreationInputTokens),
		CacheReadInputTokens:     int(resp.Usage.CacheReadInputTokens),
	}
	// Per-TTL cache-creation breakdown (only populated when the API
	// returned a CacheCreation subobject — old models / prompts w/o
	// caching leave it zero, so we conditionally read).
	usage.CacheCreationEphemeral1h = int(resp.Usage.CacheCreation.Ephemeral1hInputTokens)
	usage.CacheCreationEphemeral5m = int(resp.Usage.CacheCreation.Ephemeral5mInputTokens)

	// Emit prompt-cache telemetry so operators can chart hit ratio
	// per model. No-op when nothing was cached (all values zero).
	observability.ObservePromptCache(p.Name(), p.cfg.Model,
		usage.CacheReadInputTokens,
		usage.CacheCreationInputTokens,
		usage.CacheCreationEphemeral1h,
		usage.CacheCreationEphemeral5m,
	)

	return model.Response{
		Message:    assistant,
		StopReason: mapStopReason(string(resp.StopReason)),
		Usage:      usage,
		Model:      p.cfg.Model,
	}, nil
}

func toSDKMessages(in []model.Message) ([]sdk.MessageParam, error) {
	out := make([]sdk.MessageParam, 0, len(in))
	for _, m := range in {
		if m.Role == model.RoleSystem {
			continue
		}
		blocks, err := toSDKContent(m.Content)
		if err != nil {
			return nil, err
		}
		switch m.Role {
		case model.RoleUser:
			out = append(out, sdk.NewUserMessage(blocks...))
		case model.RoleAssistant:
			out = append(out, sdk.NewAssistantMessage(blocks...))
		default:
			return nil, fmt.Errorf("anthropic: unsupported role %q", m.Role)
		}
	}
	return out, nil
}

func toSDKContent(in []model.Content) ([]sdk.ContentBlockParamUnion, error) {
	out := make([]sdk.ContentBlockParamUnion, 0, len(in))
	for _, c := range in {
		switch c.Kind {
		case model.ContentText:
			out = append(out, sdk.NewTextBlock(c.Text))
		case model.ContentImage:
			if c.Image == nil {
				return nil, errors.New("anthropic: image content missing payload")
			}
			out = append(out, sdk.NewImageBlockBase64(c.Image.MediaType, base64Encode(c.Image.Data)))
		case model.ContentToolUse:
			if c.ToolUse == nil {
				return nil, errors.New("anthropic: tool_use content missing payload")
			}
			out = append(out, sdk.NewToolUseBlock(c.ToolUse.ID, c.ToolUse.Input, c.ToolUse.Name))
		case model.ContentToolResult:
			if c.ToolResult == nil {
				return nil, errors.New("anthropic: tool_result content missing payload")
			}
			out = append(out, sdk.NewToolResultBlock(c.ToolResult.ToolUseID, c.ToolResult.Output, c.ToolResult.IsError))
		default:
			return nil, fmt.Errorf("anthropic: unsupported content kind %q", c.Kind)
		}
	}
	return out, nil
}

// toSDKTools converts the internal tool definitions to the SDK's
// wire shape. When cacheTools is true, the LAST tool in the list
// gets a 1-hour-TTL cache_control breakpoint — the API caches the
// prefix up to and including that block, which effectively means the
// whole tools array (and everything before it: the system prompt).
// Tools rarely change turn-to-turn so a long TTL amortises well.
func toSDKTools(in []tools.Definition, cacheTools bool) []sdk.ToolUnionParam {
	out := make([]sdk.ToolUnionParam, 0, len(in))
	for i, t := range in {
		toolParam := &sdk.ToolParam{
			Name:        t.Name,
			Description: sdk.String(t.Description),
			InputSchema: toSDKInputSchema(t.InputSchema),
		}
		if cacheTools && i == len(in)-1 {
			toolParam.CacheControl = cacheEphemeral1h
		}
		out = append(out, sdk.ToolUnionParam{OfTool: toolParam})
	}
	return out
}

// wrapAPIError turns an SDK error into a model.ProviderError carrying
// the HTTP status and Retry-After, so the retry and breaker wrappers
// classify on structure rather than error text. Non-API errors (dial,
// context) are wrapped with status 0.
func wrapAPIError(prefix string, err error) error {
	wrapped := fmt.Errorf("%s: %w", prefix, err)
	var ae *sdk.Error
	if errors.As(err, &ae) {
		return model.NewProviderError(wrapped, ae.StatusCode, ae.Response)
	}
	return model.NewProviderError(wrapped, 0, nil)
}

// toSDKInputSchema maps a tool's JSON-Schema object onto the SDK's
// typed param. "properties" and "required" have dedicated fields;
// every other keyword the registry emits (additionalProperties,
// $defs, description, …) rides along in ExtraFields so the model
// sees the same contract the tool enforces at execution time. Before
// this only "properties" crossed the wire, so the model was never
// told which arguments were mandatory and strict tools surfaced as
// avoidable tool errors.
func toSDKInputSchema(schema map[string]any) sdk.ToolInputSchemaParam {
	out := sdk.ToolInputSchemaParam{Properties: schema["properties"]}
	out.Required = requiredStrings(schema["required"])
	for k, v := range schema {
		switch k {
		case "properties", "required", "type":
			continue
		}
		if out.ExtraFields == nil {
			out.ExtraFields = map[string]any{}
		}
		out.ExtraFields[k] = v
	}
	return out
}

// requiredStrings coerces the "required" keyword, which tools declare
// as either []string or []any, into the SDK's []string.
func requiredStrings(v any) []string {
	switch r := v.(type) {
	case []string:
		return r
	case []any:
		out := make([]string, 0, len(r))
		for _, e := range r {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func fromSDKResponse(resp *sdk.Message) (model.Message, error) {
	blocks := make([]model.Content, 0, len(resp.Content))
	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case sdk.TextBlock:
			blocks = append(blocks, model.Content{Kind: model.ContentText, Text: b.Text})
		case sdk.ToolUseBlock:
			raw, err := json.Marshal(b.Input)
			if err != nil {
				return model.Message{}, fmt.Errorf("anthropic: marshal tool input: %w", err)
			}
			blocks = append(blocks, model.Content{
				Kind:    model.ContentToolUse,
				ToolUse: &model.ToolUse{ID: b.ID, Name: b.Name, Input: raw},
			})
		default:
			return model.Message{}, fmt.Errorf("anthropic: unsupported content block %T", b)
		}
	}
	return model.Message{Role: model.RoleAssistant, Content: blocks}, nil
}

func mapStopReason(s string) model.StopReason {
	switch s {
	case "end_turn":
		return model.StopEndTurn
	case "tool_use":
		return model.StopToolUse
	case "max_tokens":
		return model.StopMaxTokens
	default:
		return model.StopOther
	}
}
