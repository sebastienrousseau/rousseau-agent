package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	mcpwire "github.com/sebastienrousseau/rousseau-agent/internal/mcp"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
)

func TestStartMCPClients_StreamableHTTPWithOAuthTokenFile(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := mcpwire.NewServer("remote-mcp", "0.0.20", logger)
	srv.MustRegister(mcpwire.ToolSpec{
		Name:        "ping_tool",
		Description: "echoes pong",
		InputSchema: json.RawMessage(`{"type":"object"}`),
		Handler: func(_ context.Context, _ json.RawMessage) (mcpwire.Result, error) {
			return mcpwire.Result{
				Content: []mcpwire.Content{{Type: "text", Text: "pong-over-http"}},
			}, nil
		},
	})

	ts := httptest.NewServer(srv.HTTPHandler(mcpwire.HTTPServerOptions{
		VerifyToken: func(_ context.Context, tok string) error {
			if tok != "oauth21-live-token" {
				return errors.New("bad token")
			}
			return nil
		},
	}))
	t.Cleanup(ts.Close)

	tokFile := filepath.Join(t.TempDir(), "mcp.tok")
	require.NoError(t, os.WriteFile(tokFile, []byte("oauth21-live-token\n"), 0o600))

	reg := tools.NewRegistry()
	clients, names, err := startMCPClients(context.Background(), config.MCPConfig{
		Clients: map[string]config.MCPClientConfig{
			"hosted": {
				URL:                   ts.URL,
				RequestTimeoutSeconds: 5,
				OAuth:                 config.MCPClientOAuthConfig{TokenFile: tokFile},
			},
			"static": {
				URL:   ts.URL,
				OAuth: config.MCPClientOAuthConfig{Token: "oauth21-live-token"},
			},
			"bad": {
				URL:   ts.URL,
				OAuth: config.MCPClientOAuthConfig{Token: "wrong-token"},
			},
		},
	}, reg, logger)
	require.NoError(t, err)
	t.Cleanup(func() { closeMCPClients(clients, logger) })

	assert.Len(t, clients, 2)
	assert.Contains(t, names, "mcp:hosted:ping_tool")
	assert.Contains(t, names, "mcp:static:ping_tool")

	tl, ok := reg.Get("mcp:hosted:ping_tool")
	require.True(t, ok)
	out, err := tl.Execute(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.Equal(t, "pong-over-http", out)
}
