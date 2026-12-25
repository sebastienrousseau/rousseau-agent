//go:build !no_openai

package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

func TestCompleteStructured_SendsJSONSchemaResponseFormat(t *testing.T) {
	var seen map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&seen))
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{
			"id":"chatcmpl-s1","object":"chat.completion","created":1,"model":"gpt-test",
			"choices":[{"index":0,"message":{"role":"assistant","content":"{\"answer\":\"yes\"}"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":5,"completion_tokens":4,"total_tokens":9}
		}`))
		require.NoError(t, err)
	}))
	defer srv.Close()

	p, err := New(Config{APIKey: "sk-test", Model: "gpt-test", BaseURL: srv.URL, MaxTokens: 128})
	require.NoError(t, err)

	raw, err := p.CompleteStructured(context.Background(), model.Request{
		System:   "classify",
		Messages: []model.Message{model.NewUserText("ok?")},
	}, map[string]any{"type": "object", "properties": map[string]any{"answer": map[string]any{"type": "string"}}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"answer":"yes"}`, string(raw))

	rf, _ := seen["response_format"].(map[string]any)
	assert.Equal(t, "json_schema", rf["type"])
}

func TestCompleteStructured_RejectsInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{
			"id":"chatcmpl-s2","object":"chat.completion","created":1,"model":"gpt-test",
			"choices":[{"index":0,"message":{"role":"assistant","content":"not-json"},"finish_reason":"stop"}]
		}`))
		require.NoError(t, err)
	}))
	defer srv.Close()

	p, err := New(Config{APIKey: "sk-test", Model: "gpt-test", BaseURL: srv.URL})
	require.NoError(t, err)
	_, err = p.CompleteStructured(context.Background(), model.Request{
		Messages: []model.Message{model.NewUserText("hi")},
	}, map[string]any{"type": "object"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not valid JSON")
}
