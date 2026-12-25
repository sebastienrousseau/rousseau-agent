package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
)

type benchEchoTool struct{}

func (benchEchoTool) Name() string        { return "bench_echo" }
func (benchEchoTool) Description() string { return "side-effect-free echo tool" }
func (benchEchoTool) InputSchema() map[string]any {
	return map[string]any{"type": "object"}
}
func (benchEchoTool) Execute(_ context.Context, input json.RawMessage) (string, error) {
	return string(input), nil
}

type bench20ToolProvider struct {
	step int
}

func (*bench20ToolProvider) Name() string { return "bench-20-tools" }

func (p *bench20ToolProvider) Complete(_ context.Context, _ Request) (Response, error) {
	p.step++
	if p.step <= 20 {
		return Response{
			Model:      "bench-model",
			StopReason: StopToolUse,
			Message: Message{
				Role: RoleAssistant,
				Content: []Content{{
					Kind: ContentToolUse,
					ToolUse: &ToolUse{
						ID:    fmt.Sprintf("tu-%d", p.step),
						Name:  "bench_echo",
						Input: json.RawMessage(fmt.Sprintf(`{"n":%d}`, p.step)),
					},
				}},
			},
		}, nil
	}
	return Response{
		Model:      "bench-model",
		StopReason: StopEndTurn,
		Message:    NewAssistantText("done"),
	}, nil
}

type benchCountingRecall struct {
	calls atomic.Int64
}

func (r *benchCountingRecall) SystemAppendix(context.Context, *Session) string {
	r.calls.Add(1)
	return "prior context snippet"
}

// BenchmarkTurn_20Tools_SingleRecall verifies the Performance 10/10 bar:
// a 20-tool turn executes exactly one recall query per turn (recalls/turn == 1).
func BenchmarkTurn_20Tools_SingleRecall(b *testing.B) {
	reg := tools.NewRegistry()
	reg.MustRegister(benchEchoTool{})
	recall := &benchCountingRecall{}

	b.ResetTimer()
	for range b.N {
		prov := &bench20ToolProvider{}
		ag := New(prov, reg, silentLogger(), Options{
			MaxIterations:  25,
			RecallProvider: recall,
		})
		sess := NewSession("bench-20")
		sess.Append(NewUserText("run 20 tools"))
		if _, err := ag.Turn(context.Background(), sess); err != nil {
			b.Fatalf("turn failed: %v", err)
		}
	}
	b.StopTimer()

	recallsPerTurn := float64(recall.calls.Load()) / float64(b.N)
	b.ReportMetric(recallsPerTurn, "recalls/turn")
	if recallsPerTurn != 1 {
		b.Fatalf("expected 1 recall/turn, got %.2f", recallsPerTurn)
	}
}
