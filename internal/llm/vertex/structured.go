//go:build !no_vertex

package vertex

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

const structuredToolName = "structured_output"

type vertexStructuredRequest struct {
	AnthropicVersion string           `json:"anthropic_version"`
	MaxTokens        int64            `json:"max_tokens"`
	System           string           `json:"system,omitempty"`
	Messages         []vertexMessage  `json:"messages"`
	Tools            []vertexToolSpec `json:"tools"`
	ToolChoice       map[string]any   `json:"tool_choice"`
}

type vertexToolSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// CompleteStructured implements agent.StructuredCompleter using Anthropic-on-Vertex's
// native forced tool_choice with a schema-constrained tool.
func (p *Provider) CompleteStructured(ctx context.Context, req model.Request, schema map[string]any) (json.RawMessage, error) {
	body, err := marshalStructuredVertexBody(req, p.cfg.MaxTokens, schema)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("vertex: structured: request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, model.NewProviderError(fmt.Errorf("vertex: structured: post: %w", err), 0, nil)
	}
	defer func() { _ = resp.Body.Close() }()
	return parseStructuredVertexResponse(resp)
}

func marshalStructuredVertexBody(req model.Request, maxTokens int64, schema map[string]any) ([]byte, error) {
	msgs := make([]vertexMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == model.RoleSystem {
			continue
		}
		content, err := toVertexContent(m.Content)
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, vertexMessage{Role: string(m.Role), Content: content})
	}
	body, err := json.Marshal(vertexStructuredRequest{
		AnthropicVersion: "vertex-2023-10-16",
		MaxTokens:        maxTokens,
		System:           req.System,
		Messages:         msgs,
		Tools: []vertexToolSpec{{
			Name:        structuredToolName,
			Description: "Emit the final JSON object conforming strictly to the schema.",
			InputSchema: schema,
		}},
		ToolChoice: map[string]any{"type": "tool", "name": structuredToolName},
	})
	if err != nil {
		return nil, fmt.Errorf("vertex: structured: marshal: %w", err)
	}
	return body, nil
}

func parseStructuredVertexResponse(resp *http.Response) (json.RawMessage, error) {
	rb, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	if err != nil {
		return nil, fmt.Errorf("vertex: structured: read: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, model.NewProviderError(fmt.Errorf("vertex: HTTP %d: %s", resp.StatusCode, truncate(string(rb), 400)), resp.StatusCode, resp)
	}
	var parsed vertexResponse
	if err := json.Unmarshal(rb, &parsed); err != nil {
		return nil, fmt.Errorf("vertex: structured: parse: %w", err)
	}
	for _, c := range parsed.Content {
		if c.Type == "tool_use" && c.Name == structuredToolName {
			raw, mErr := json.Marshal(c.Input)
			if mErr != nil || len(raw) == 0 || string(raw) == "null" {
				return nil, errors.New("vertex: structured: empty tool_use input")
			}
			return raw, nil
		}
	}
	return nil, fmt.Errorf("vertex: structured: response lacked %s tool_use block", structuredToolName)
}
