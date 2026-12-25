package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"

	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
)

// ErrToolLoop is returned when the model repeats the exact same
// (tool, canonical input) invocation beyond the configured cap.
var ErrToolLoop = errors.New("agent: identical tool call loop detected")

const (
	defaultMaxIdenticalToolCalls = 3
	defaultParallelTools         = 4
	loopGuardCapacity            = 64
)

// ReadOnlyTool is an optional interface implemented by tools whose
// Call has no side effects and is safe to run concurrently within one
// model response.
type ReadOnlyTool interface {
	ReadOnly() bool
}

type loopGuard struct {
	limit  int
	counts map[string]int
	order  []string
}

func newLoopGuard(limit int) *loopGuard {
	if limit < 0 {
		return nil
	}
	if limit == 0 {
		limit = defaultMaxIdenticalToolCalls
	}
	return &loopGuard{
		limit:  limit,
		counts: make(map[string]int, 16),
	}
}

func (g *loopGuard) record(name string, canonical []byte) bool {
	if g == nil {
		return false
	}
	sum := sha256.Sum256(canonical)
	key := name + ":" + hex.EncodeToString(sum[:])
	if _, exists := g.counts[key]; !exists {
		if len(g.order) >= loopGuardCapacity {
			oldest := g.order[0]
			g.order = g.order[1:]
			delete(g.counts, oldest)
		}
		g.order = append(g.order, key)
	}
	g.counts[key]++
	return g.counts[key] > g.limit
}

func (a *Agent) parallelLimit() int {
	if a.opts.ParallelTools < 0 {
		return 1
	}
	if a.opts.ParallelTools == 0 {
		return defaultParallelTools
	}
	return a.opts.ParallelTools
}

func (a *Agent) allReadOnly(uses []*ToolUse) bool {
	if len(uses) < 2 || a.parallelLimit() <= 1 {
		return false
	}
	for _, use := range uses {
		t, ok := a.registry.Get(use.Name)
		if !ok {
			return false
		}
		ro, ok := t.(ReadOnlyTool)
		if !ok || !ro.ReadOnly() {
			return false
		}
	}
	return true
}

func (a *Agent) runToolsParallel(ctx context.Context, uses []*ToolUse, sessionID string) []Content {
	results := make([]Content, len(uses))
	sem := make(chan struct{}, a.parallelLimit())
	var wg sync.WaitGroup
	for i, use := range uses {
		wg.Add(1)
		go func(idx int, u *ToolUse) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[idx] = a.runOneTool(ctx, u, sessionID)
		}(i, use)
	}
	wg.Wait()
	return results
}

func loopErrorResult(use *ToolUse, limit int) Content {
	return errorResult(use, fmt.Sprintf("%s: %s called identically more than %d times", ErrToolLoop, use.Name, limit))
}

func (a *Agent) checkLoopGuard(ctx context.Context, uses []*ToolUse, sessionID string, lg *loopGuard) ([]Content, bool) {
	if lg == nil {
		return nil, false
	}
	for i, use := range uses {
		canonical, err := CanonicalInput(use.Input)
		if err != nil || !lg.record(use.Name, canonical) {
			continue
		}
		results := make([]Content, 0, len(uses))
		for _, prior := range uses[:i] {
			results = append(results, a.runOneTool(ctx, prior, sessionID))
		}
		results = append(results, loopErrorResult(use, lg.limit))
		results = append(results, cancelledResults(uses[i+1:], ErrToolLoop)...)
		return results, true
	}
	return nil, false
}

func (a *Agent) prepareTurnPrompt(ctx context.Context, s *Session, iter int, prev string) string {
	steered := drainSteered(ctx)
	for _, m := range steered {
		s.Append(m)
	}
	if iter == 0 || len(steered) > 0 {
		return a.systemPrompt(ctx, s)
	}
	return prev
}

func ensureReadOnlyInterface(_ tools.Tool) {}
