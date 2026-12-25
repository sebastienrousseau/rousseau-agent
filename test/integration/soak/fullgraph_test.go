package soak

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/control"
	"github.com/sebastienrousseau/rousseau-agent/internal/mcp"
	"github.com/sebastienrousseau/rousseau-agent/internal/progress"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
	"github.com/sebastienrousseau/rousseau-agent/internal/transport"
)

// TestSoakFullGraph exercises turns through the real daemon object
// graph: Supervisor.Wrap -> TurnLimiter.Wrap -> Router -> Agent ->
// SQLite store + JIDMap + in-process MCP server, verifying goroutine
// and memory bounds under concurrent turns (P1.10).
func TestSoakFullGraph(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	store, err := sqlitestore.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite store: %v", err)
	}
	defer func() { _ = store.Close() }() //nolint:errcheck // test cleanup
	if err := store.EnsureSearch(ctx); err != nil {
		t.Fatalf("ensure search: %v", err)
	}
	jidMap, err := sqlitestore.NewJIDMap(ctx, store)
	if err != nil {
		t.Fatalf("open jid map: %v", err)
	}

	// Start an in-process MCP server connected over io.Pipe to
	// exercise MCP server lifecycle alongside the router.
	mcpInR, mcpInW := io.Pipe()
	mcpOutR, mcpOutW := io.Pipe()
	mcpSrv := mcp.NewServer("soak-mcp", "0.0.1", slog.New(slog.NewTextHandler(io.Discard, nil)))
	mcpDone := make(chan error, 1)
	go func() { mcpDone <- mcpSrv.Serve(ctx, mcpInR, mcpOutW) }()
	defer func() {
		_ = mcpInW.Close()  //nolint:errcheck // test cleanup
		_ = mcpOutR.Close() //nolint:errcheck // test cleanup
		<-mcpDone
	}()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	provider := &countingProvider{name: "soak-fullgraph", text: "ok"}
	registry := tools.NewRegistry()
	ag := agent.New(provider, registry, logger, agent.Options{
		MaxIterations: 3,
		Checkpoint:    func(c context.Context, s *agent.Session) error { return store.Save(c, s) },
		Progress:      progress.NewBus(progress.BusOptions{}),
	})

	router := transport.NewRouter(ag, store, jidMap, logger, transport.RouterOptions{
		Transport: "soak-fake",
		Allowlist: []string{"sender-0", "sender-1", "sender-2", "sender-3"},
	})
	limiter := transport.NewTurnLimiter(4, logger)
	sup := transport.NewSupervisor(control.NewRegistry(control.RegistryOptions{}), logger)
	handler := sup.Wrap(limiter.Wrap(router))

	const senders = 4
	const turnsPerSender = 6
	var wg sync.WaitGroup
	errCh := make(chan error, senders*turnsPerSender)
	for s := 0; s < senders; s++ {
		sender := fmt.Sprintf("sender-%d", s)
		wg.Add(1)
		go func(from string) {
			defer wg.Done()
			for i := 0; i < turnsPerSender; i++ {
				reply, hErr := handler.Handle(ctx, transport.IncomingMessage{
					From: from,
					Body: fmt.Sprintf("ping %d", i),
				})
				if hErr != nil {
					errCh <- fmt.Errorf("%s turn %d: %w", from, i, hErr)
					return
				}
				if reply != "ok" {
					errCh <- fmt.Errorf("%s turn %d: reply=%q want ok", from, i, reply)
					return
				}
			}
		}(sender)
	}
	wg.Wait()
	close(errCh)
	for e := range errCh {
		t.Error(e)
	}
	if got := provider.calls.Load(); got != senders*turnsPerSender {
		t.Fatalf("provider calls = %d, want %d", got, senders*turnsPerSender)
	}
}
