//go:build !no_openai

package openai

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	sdk "github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

// CompleteStructured implements agent.StructuredCompleter using OpenAI's
// native response_format json_schema strict mode.
func (p *Provider) CompleteStructured(ctx context.Context, req model.Request, schema map[string]any) (json.RawMessage, error) {
	msgs, err := toSDKMessages(req.System, req.Messages)
	if err != nil {
		return nil, err
	}
	params := sdk.ChatCompletionNewParams{
		Model:    p.cfg.Model,
		Messages: msgs,
		ResponseFormat: sdk.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{
				JSONSchema: shared.ResponseFormatJSONSchemaJSONSchemaParam{
					Name:   "structured_output",
					Schema: schema,
					Strict: sdk.Bool(true),
				},
			},
		},
	}
	if p.cfg.MaxTokens > 0 {
		params.MaxTokens = sdk.Int(p.cfg.MaxTokens)
	}
	resp, err := p.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, wrapAPIError(p.Name()+": structured", err)
	}
	parsed, err := fromSDKResponse(resp)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(collectText(parsed.Message.Content))
	if text == "" {
		return nil, errors.New("openai: structured: empty assistant content")
	}
	if !json.Valid([]byte(text)) {
		return nil, errors.New("openai: structured: assistant content is not valid JSON")
	}
	return json.RawMessage(text), nil
}
