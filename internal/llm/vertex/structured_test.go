//go:build !no_vertex

package vertex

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

func TestCompleteStructured_SendsForcedToolChoice(t *testing.T) {
	var seen map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&seen))
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{
			"id":"v_1","type":"message","role":"assistant","stop_reason":"tool_use",
			"content":[{"type":"tool_use","id":"tu_1","name":"structured_output","input":{"answer":"no","confidence":0.8}}]
		}`))
		require.NoError(t, err)
	}))
	defer srv.Close()

	p := &Provider{http: srv.Client(), cfg: Config{MaxTokens: 256}, url: srv.URL}
	raw, err := p.CompleteStructured(context.Background(), model.Request{
		System:   "judge",
		Messages: []model.Message{model.NewUserText("check")},
	}, map[string]any{"type": "object"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"answer":"no","confidence":0.8}`, string(raw))

	tc, _ := seen["tool_choice"].(map[string]any)
	assert.Equal(t, "tool", tc["type"])
	assert.Equal(t, structuredToolName, tc["name"])
}

func TestCompleteStructured_ErrorsWithoutToolUse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"v_2","type":"message","role":"assistant","content":[{"type":"text","text":"hi"}]}`)) //nolint:errcheck
	}))
	defer srv.Close()

	p := &Provider{http: srv.Client(), cfg: Config{MaxTokens: 256}, url: srv.URL}
	_, err := p.CompleteStructured(context.Background(), model.Request{
		Messages: []model.Message{
			{Role: model.RoleSystem, Content: []model.Content{{Kind: model.ContentText, Text: "sys"}}},
			model.NewUserText("check"),
		},
	}, map[string]any{"type": "object"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "lacked structured_output")
}

func TestCompleteStructured_ErrorPaths(t *testing.T) {
	t.Run("http error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "rate limited", http.StatusTooManyRequests)
		}))
		defer srv.Close()
		p := &Provider{http: srv.Client(), cfg: Config{MaxTokens: 64}, url: srv.URL}
		_, err := p.CompleteStructured(context.Background(), model.Request{Messages: []model.Message{model.NewUserText("hi")}}, map[string]any{"type": "object"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "HTTP 429")
	})
	t.Run("invalid json", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{broken`)) //nolint:errcheck
		}))
		defer srv.Close()
		p := &Provider{http: srv.Client(), cfg: Config{MaxTokens: 64}, url: srv.URL}
		_, err := p.CompleteStructured(context.Background(), model.Request{Messages: []model.Message{model.NewUserText("hi")}}, map[string]any{"type": "object"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "parse")
	})
	t.Run("empty tool_use input", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"content":[{"type":"tool_use","name":"structured_output","input":null}]}`)) //nolint:errcheck
		}))
		defer srv.Close()
		p := &Provider{http: srv.Client(), cfg: Config{MaxTokens: 64}, url: srv.URL}
		_, err := p.CompleteStructured(context.Background(), model.Request{Messages: []model.Message{model.NewUserText("hi")}}, map[string]any{"type": "object"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty tool_use input")
	})
	t.Run("bad image content and bad url", func(t *testing.T) {
		p := &Provider{http: http.DefaultClient, cfg: Config{MaxTokens: 64}, url: "://bad-url"}
		_, err := p.CompleteStructured(context.Background(), model.Request{
			Messages: []model.Message{{Role: model.RoleUser, Content: []model.Content{{Kind: model.ContentImage}}}},
		}, map[string]any{"type": "object"})
		require.Error(t, err)
		_, err = p.CompleteStructured(context.Background(), model.Request{
			Messages: []model.Message{model.NewUserText("hi")},
		}, map[string]any{"type": "object"})
		require.Error(t, err)
	})
}
