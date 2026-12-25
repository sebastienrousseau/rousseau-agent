package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	sdk "github.com/anthropics/anthropic-sdk-go"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

const structuredToolName = "structured_output"

// CompleteStructured implements agent.StructuredCompleter using Anthropic's
// native forced tool_choice with a single schema-constrained tool.
func (p *Provider) CompleteStructured(ctx context.Context, req model.Request, schema map[string]any) (json.RawMessage, error) {
	msgs, err := toSDKMessages(req.Messages)
	if err != nil {
		return nil, err
	}
	schemaParam := sdk.ToolInputSchemaParam{
		Properties: schema["properties"],
		Required:   toStringSlice(schema["required"]),
	}
	tool := sdk.ToolUnionParamOfTool(schemaParam, structuredToolName)
	tool.OfTool.Description = sdk.String("Emit the final JSON object conforming strictly to the schema.")

	params := sdk.MessageNewParams{
		Model:      p.cfg.Model,
		MaxTokens:  p.cfg.MaxTokens,
		Messages:   msgs,
		Tools:      []sdk.ToolUnionParam{tool},
		ToolChoice: sdk.ToolChoiceParamOfTool(structuredToolName),
	}
	if req.System != "" {
		params.System = []sdk.TextBlockParam{{Text: req.System}}
	}
	resp, err := p.client.Messages.New(ctx, params)
	if err != nil {
		return nil, wrapAPIError("anthropic: structured", err)
	}
	for _, b := range resp.Content {
		if b.Type == "tool_use" && b.Name == structuredToolName {
			if len(b.Input) == 0 {
				return nil, errors.New("anthropic: structured: empty tool_use input")
			}
			return json.RawMessage(b.Input), nil
		}
	}
	return nil, fmt.Errorf("anthropic: structured: response lacked %s tool_use block", structuredToolName)
}

func toStringSlice(v any) []string {
	switch s := v.(type) {
	case []string:
		return s
	case []any:
		out := make([]string, 0, len(s))
		for _, item := range s {
			if str, ok := item.(string); ok {
				out = append(out, str)
			}
		}
		return out
	default:
		return nil
	}
}
