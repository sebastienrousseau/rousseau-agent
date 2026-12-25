package soak

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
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

// TestSoak drives a synthetic workload through the real daemon object
// graph (Supervisor -> TurnLimiter -> Router -> Agent -> SQLite store
// + JIDMap + in-process stdio MCP server + Progress bus) while
// [Monitor] samples runtime + FD counts and enforces leak invariants.
// Duration is controlled by SOAK_DURATION (default 30s; 30m PR; 5h30m
// nightly).
func TestSoak(t *testing.T) {
	if testing.Short() {
		t.Skip("soak: skipped under -short")
	}
	dur := parseDurationEnv("SOAK_DURATION", 30*time.Second)
	sampleEvery := parseDurationEnv("SOAK_SAMPLE_INTERVAL", pickSampleInterval(dur))
	rate := parseDurationEnv("SOAK_MESSAGE_INTERVAL", 500*time.Millisecond)
	reportPath := os.Getenv("SOAK_REPORT")
	if reportPath == "" {
		reportPath = "/tmp/soak-report.md"
	}
	t.Logf("soak: duration=%s sample=%s rate=%s", dur, sampleEvery, rate)

	graph := newSoakGraph(t)
	defer graph.close()

	monitor := NewMonitor(sampleEvery)
	monitor.Start()

	warmUpGraph(t, graph, 4)

	driverCtx, cancelDriver := context.WithTimeout(context.Background(), dur)
	defer cancelDriver()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		driveGraphLoop(driverCtx, graph, rate)
	}()
	wg.Wait()

	samples := monitor.Stop()
	baselineAfter := pickBaselineAfter(dur)
	invariants := CheckInvariants(samples, baselineAfter)

	notes := []string{
		fmt.Sprintf("provider calls: %d", graph.provider.calls.Load()),
		fmt.Sprintf("turns completed: %d", graph.turns.Load()),
		fmt.Sprintf("graph: Supervisor(TurnLimiter(Router(Agent+SQLite+MCP)))"),
		fmt.Sprintf("baseline sampled after: %s", baselineAfter),
		fmt.Sprintf("runtime.NumCPU: %d", runtime.NumCPU()),
	}
	report := Report(dur, samples, invariants, notes)
	if err := WriteReport(reportPath, report); err != nil {
		t.Logf("soak: WriteReport failed: %v", err)
	}
	for _, inv := range invariants {
		if !inv.Passed {
			t.Errorf("invariant %q failed: %s", inv.Name, inv.Message)
		}
	}
}

type soakGraph struct {
	handler  transport.Handler
	provider *countingProvider
	turns    atomic.Int64
	cleanup  func()
}

func (g *soakGraph) close() {
	if g.cleanup != nil {
		g.cleanup()
	}
}

func newSoakGraph(t *testing.T) *soakGraph {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	store, err := sqlitestore.Open(ctx, ":memory:")
	if err != nil {
		cancel()
		t.Fatalf("open sqlite store: %v", err)
	}
	if err := store.EnsureSearch(ctx); err != nil {
		cancel()
		_ = store.Close() //nolint:errcheck // cleanup
		t.Fatalf("ensure search: %v", err)
	}
	jidMap, err := sqlitestore.NewJIDMap(ctx, store)
	if err != nil {
		cancel()
		_ = store.Close() //nolint:errcheck // cleanup
		t.Fatalf("open jid map: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mcpInR, mcpInW := io.Pipe()
	mcpOutR, mcpOutW := io.Pipe()
	mcpSrv := mcp.NewServer("soak-mcp", "0.0.20", logger)
	mcpDone := make(chan error, 1)
	go func() { mcpDone <- mcpSrv.Serve(ctx, mcpInR, mcpOutW) }()

	provider := &countingProvider{name: "soak-fake", text: "ok"}
	ag := agent.New(provider, tools.NewRegistry(), logger, agent.Options{
		MaxIterations: 3,
		Checkpoint:    func(c context.Context, s *agent.Session) error { return store.Save(c, s) },
		Progress:      progress.NewBus(progress.BusOptions{}),
	})
	router := transport.NewRouter(ag, store, jidMap, logger, transport.RouterOptions{
		Transport: "soak-fake",
		Allowlist: []string{"soak-sender-0", "soak-sender-1"},
	})
	limiter := transport.NewTurnLimiter(4, logger)
	sup := transport.NewSupervisor(control.NewRegistry(control.RegistryOptions{}), logger)
	handler := sup.Wrap(limiter.Wrap(router))

	return &soakGraph{
		handler:  handler,
		provider: provider,
		cleanup: func() {
			cancel()
			_ = mcpInW.Close()  //nolint:errcheck // cleanup
			_ = mcpOutR.Close() //nolint:errcheck // cleanup
			<-mcpDone
			_ = store.Close() //nolint:errcheck // cleanup
		},
	}
}

func warmUpGraph(t *testing.T, g *soakGraph, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if _, err := g.handler.Handle(context.Background(), transport.IncomingMessage{
			From: "soak-sender-0",
			Body: fmt.Sprintf("warm-up-%d", i),
		}); err != nil {
			t.Fatalf("warm-up handle: %v", err)
		}
		g.turns.Add(1)
	}
}

func driveGraphLoop(ctx context.Context, g *soakGraph, rate time.Duration) {
	t := time.NewTicker(rate)
	defer t.Stop()
	var tick int64
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			tick++
			sender := fmt.Sprintf("soak-sender-%d", tick%2)
			body := fmt.Sprintf("drive-%d", tick)
			if tick%100 == 0 {
				body = "/new"
			}
			if _, err := g.handler.Handle(ctx, transport.IncomingMessage{
				From: sender,
				Body: body,
			}); err != nil {
				return
			}
			g.turns.Add(1)
		}
	}
}

// countingProvider is a canned agent.Provider for the soak loop.
type countingProvider struct {
	name  string
	text  string
	calls atomic.Int64
}

func (c *countingProvider) Name() string { return c.name }

func (c *countingProvider) Complete(_ context.Context, _ agent.Request) (agent.Response, error) {
	c.calls.Add(1)
	return agent.Response{
		Message:    agent.NewAssistantText(c.text),
		StopReason: agent.StopEndTurn,
		Usage:      agent.Usage{InputTokens: 5, OutputTokens: 3},
	}, nil
}

func pickSampleInterval(dur time.Duration) time.Duration {
	target := dur / 50
	if target < 200*time.Millisecond {
		return 200 * time.Millisecond
	}
	if target > 5*time.Minute {
		return 5 * time.Minute
	}
	return target
}

func pickBaselineAfter(dur time.Duration) time.Duration {
	base := dur / 10
	if base > 30*time.Minute {
		return 30 * time.Minute
	}
	if base < 500*time.Millisecond {
		return 500 * time.Millisecond
	}
	return base
}

func parseDurationEnv(key string, dflt time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return dflt
	}
	if n, err := strconv.Atoi(v); err == nil {
		return time.Duration(n) * time.Second
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return dflt
	}
	return d
}
