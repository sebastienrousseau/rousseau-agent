package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	mcpwire "github.com/sebastienrousseau/rousseau-agent/internal/mcp"
	mcpclient "github.com/sebastienrousseau/rousseau-agent/internal/mcp/client"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
	mcpadapter "github.com/sebastienrousseau/rousseau-agent/internal/tools/mcp"
)

// mcpClientCloser is the lifecycle handle for a started MCP client
// (stdio subprocess or Streamable HTTP client).
type mcpClientCloser interface {
	Name() string
	Close() error
}

// startMCPClients spawns every configured MCP server (stdio or Streamable
// HTTP), walks its tools/list, and registers each discovered tool with
// registry under "mcp:<name>:<tool>".
func startMCPClients(ctx context.Context, cfg config.MCPConfig, registry *tools.Registry, logger *slog.Logger) ([]mcpClientCloser, []string, error) {
	if registry == nil {
		return nil, nil, errors.New("cli/mcp_clients: nil registry")
	}
	if len(cfg.Clients) == 0 {
		return nil, nil, nil
	}

	names := make([]string, 0, len(cfg.Clients))
	for n := range cfg.Clients {
		names = append(names, n)
	}
	sort.Strings(names)

	clients := make([]mcpClientCloser, 0, len(names))
	registeredAll := make([]string, 0)

	for _, name := range names {
		cl, registered, ok := startOneMCPClient(ctx, name, cfg.Clients[name], registry, logger)
		if !ok {
			continue
		}
		clients = append(clients, cl)
		registeredAll = append(registeredAll, registered...)
	}

	return clients, registeredAll, nil
}

func startOneMCPClient(ctx context.Context, name string, spec config.MCPClientConfig, registry *tools.Registry, logger *slog.Logger) (mcpClientCloser, []string, bool) {
	if spec.URL != "" {
		return startHTTPMCPClient(ctx, name, spec, registry, logger)
	}
	if spec.Command == "" {
		logger.Warn("mcp.client.skip",
			slog.String("name", name),
			slog.String("reason", "empty command and url"),
		)
		return nil, nil, false
	}
	clientCfg := mcpclient.Config{
		Name:           name,
		Command:        spec.Command,
		Args:           spec.Args,
		Env:            spec.Env,
		EnvPassthrough: spec.EnvPassthrough,
		StartTimeout:   time.Duration(spec.StartTimeoutSeconds) * time.Second,
		RequestTimeout: time.Duration(spec.RequestTimeoutSeconds) * time.Second,
		Logger:         logger,
		ClientVersion:  version,
	}
	cl, err := mcpclient.New(ctx, clientCfg)
	if err != nil {
		logger.Warn("mcp.client.start_failed",
			slog.String("name", name),
			slog.String("command", spec.Command),
			slog.String("err", err.Error()),
		)
		return nil, nil, false
	}
	return registerStartedMCPClient(ctx, name, cl, cl, registry, logger)
}

func startHTTPMCPClient(ctx context.Context, name string, spec config.MCPClientConfig, registry *tools.Registry, logger *slog.Logger) (mcpClientCloser, []string, bool) {
	hc := mcpwire.NewHTTPClient(spec.URL, buildMCPTokenProvider(spec.OAuth))
	hc.ServerName = name
	if spec.RequestTimeoutSeconds > 0 {
		hc.Client = &http.Client{Timeout: time.Duration(spec.RequestTimeoutSeconds) * time.Second}
	}
	return registerStartedMCPClient(ctx, name, hc, hc, registry, logger)
}

func registerStartedMCPClient(ctx context.Context, name string, tc mcpadapter.ToolClient, cl mcpClientCloser, registry *tools.Registry, logger *slog.Logger) (mcpClientCloser, []string, bool) {
	registered, err := mcpadapter.RegisterToolClient(ctx, registry, tc)
	if err != nil {
		logger.Warn("mcp.client.register_partial",
			slog.String("name", name),
			slog.Int("registered", len(registered)),
			slog.String("err", err.Error()),
		)
		_ = cl.Close() //nolint:errcheck // best-effort cleanup
		return nil, nil, false
	}
	logger.Info("mcp.client.registered",
		slog.String("name", name),
		slog.Int("tool_count", len(registered)),
	)
	return cl, registered, true
}

func buildMCPTokenProvider(cfg config.MCPClientOAuthConfig) func(context.Context) (string, error) {
	if cfg.TokenFile != "" {
		path := cfg.TokenFile
		return func(context.Context) (string, error) {
			b, err := os.ReadFile(path)
			if err != nil {
				return "", fmt.Errorf("read oauth token_file: %w", err)
			}
			tok := strings.TrimSpace(string(b))
			if tok == "" {
				return "", errors.New("oauth token_file is empty")
			}
			return tok, nil
		}
	}
	if cfg.Token != "" {
		tok := strings.TrimSpace(cfg.Token)
		return func(context.Context) (string, error) { return tok, nil }
	}
	return nil
}

// closeMCPClients closes every client in the slice, logging any error
// but never returning one — shutdown is best-effort. Safe to call with
// a nil or empty slice.
func closeMCPClients(clients []mcpClientCloser, logger *slog.Logger) {
	for _, cl := range clients {
		if cl == nil {
			continue
		}
		if err := cl.Close(); err != nil {
			logger.Warn("mcp.client.close_failed",
				slog.String("name", cl.Name()),
				slog.String("err", err.Error()),
			)
		}
	}
}
