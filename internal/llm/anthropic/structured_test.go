package anthropic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sdk "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

func TestCompleteStructured_ForcesToolChoiceAndReturnsInput(t *testing.T) {
	var seenBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := readAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(body, &seenBody))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-4-6",
			"stop_reason":"tool_use",
			"content":[{"type":"tool_use","id":"tu_1","name":"structured_output","input":{"answer":"yes","confidence":0.9}}],
			"usage":{"input_tokens":10,"output_tokens":5}
		}`)) //nolint:errcheck // test fixture
	}))
	defer server.Close()

	p := &Provider{
		client: sdk.NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL)),
		cfg:    Config{APIKey: "test", Model: "claude-sonnet-4-6", MaxTokens: 256},
	}
	schema := map[string]any{
		"type":       "object",
		"required":   []any{"answer", "confidence"},
		"properties": map[string]any{"answer": map[string]any{"type": "string"}, "confidence": map[string]any{"type": "number"}},
	}
	raw, err := p.CompleteStructured(context.Background(), model.Request{
		System:   "classify",
		Messages: []model.Message{model.NewUserText("ok?")},
	}, schema)
	require.NoError(t, err)
	assert.JSONEq(t, `{"answer":"yes","confidence":0.9}`, string(raw))
	tc, _ := seenBody["tool_choice"].(map[string]any)
	assert.Equal(t, "tool", tc["type"])
	assert.Equal(t, structuredToolName, tc["name"])
}

func TestCompleteStructured_ErrorsWhenNoToolUseBlock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_2","type":"message","role":"assistant","content":[{"type":"text","text":"oops"}]}`)) //nolint:errcheck
	}))
	defer server.Close()

	p := &Provider{
		client: sdk.NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL)),
		cfg:    Config{APIKey: "test", Model: "claude-sonnet-4-6", MaxTokens: 256},
	}
	_, err := p.CompleteStructured(context.Background(), model.Request{
		Messages: []model.Message{model.NewUserText("hi")},
	}, map[string]any{"type": "object", "required": []string{"a"}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "lacked structured_output")
}
