package agent

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
)

type countingRecall struct {
	calls atomic.Int32
}

func (c *countingRecall) SystemAppendix(context.Context, *Session) string {
	c.calls.Add(1)
	return "# Recalled"
}

type readOnlyEchoTool struct {
	name    string
	active  *atomic.Int32
	maxSeen *atomic.Int32
}

func (r *readOnlyEchoTool) Name() string        { return r.name }
func (r *readOnlyEchoTool) Description() string { return "read-only echo" }
func (r *readOnlyEchoTool) InputSchema() map[string]any {
	return map[string]any{"type": "object"}
}
func (r *readOnlyEchoTool) ReadOnly() bool { return true }
func (r *readOnlyEchoTool) Execute(_ context.Context, in json.RawMessage) (string, error) {
	if r.active != nil {
		cur := r.active.Add(1)
		for {
			prev := r.maxSeen.Load()
			if cur <= prev || r.maxSeen.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(15 * time.Millisecond)
		r.active.Add(-1)
	}
	return string(in), nil
}

type multiToolProvider struct {
	remaining int
	sameInput bool
	step      int
}

func (*multiToolProvider) Name() string { return "multi-tool-fake" }
func (p *multiToolProvider) Complete(_ context.Context, _ Request) (Response, error) {
	if p.step < p.remaining {
		p.step++
		in := json.RawMessage(`{"n":1}`)
		if !p.sameInput {
			in, _ = json.Marshal(map[string]int{"n": p.step}) //nolint:errcheck // map[string]int always marshals
		}
		return Response{
			StopReason: StopToolUse,
			Message: Message{
				Role: RoleAssistant,
				Content: []Content{{
					Kind: ContentToolUse,
					ToolUse: &ToolUse{
						ID:    "call-" + string(rune('a'+(p.step%26))),
						Name:  "ro_echo",
						Input: in,
					},
				}},
			},
		}, nil
	}
	return Response{
		StopReason: StopEndTurn,
		Message:    Message{Role: RoleAssistant, Content: []Content{{Kind: ContentText, Text: "done"}}},
	}, nil
}

func TestRecallAppendix_ComputedOnceAcrossTwentyToolTurn(t *testing.T) {
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(&readOnlyEchoTool{name: "ro_echo"}))
	rec := &countingRecall{}
	prov := &multiToolProvider{remaining: 20}
	ag := New(prov, reg, nil, Options{
		MaxIterations:         25,
		RecallProvider:        rec,
		MaxIdenticalToolCalls: 3,
	})
	sess := NewSession("recall-once")
	sess.Append(Message{Role: RoleUser, Content: []Content{{Kind: ContentText, Text: "run 20 tools"}}})

	msg, err := ag.Turn(context.Background(), sess)
	require.NoError(t, err)
	assert.Contains(t, finalText(msg), "done")
	assert.Equal(t, int32(1), rec.calls.Load(), "recall must run once per turn across 20 tool round-trips")
}

func TestLoopGuard_StopsAfterThreeIdenticalCalls(t *testing.T) {
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(&readOnlyEchoTool{name: "ro_echo"}))
	prov := &multiToolProvider{remaining: 10, sameInput: true}
	ag := New(prov, reg, nil, Options{
		MaxIterations:         12,
		MaxIdenticalToolCalls: 3,
	})
	sess := NewSession("loop-stop")
	sess.Append(Message{Role: RoleUser, Content: []Content{{Kind: ContentText, Text: "loop"}}})

	_, err := ag.Turn(context.Background(), sess)
	require.ErrorIs(t, err, ErrToolLoop)
	// Session must end on a well-formed tool_result message.
	last := sess.Messages[len(sess.Messages)-1]
	assert.Equal(t, RoleUser, last.Role)
	require.NotEmpty(t, last.Content)
	assert.Equal(t, ContentToolResult, last.Content[0].Kind)
	assert.True(t, last.Content[0].ToolResult.IsError)
}

func TestParallelTools_RunsReadOnlyToolsConcurrently(t *testing.T) {
	var active, maxSeen atomic.Int32
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(&readOnlyEchoTool{name: "ro_echo", active: &active, maxSeen: &maxSeen}))
	ag := New(&multiToolProvider{}, reg, nil, Options{ParallelTools: 3})

	msg := Message{
		Role: RoleAssistant,
		Content: []Content{
			{Kind: ContentToolUse, ToolUse: &ToolUse{ID: "1", Name: "ro_echo", Input: json.RawMessage(`{"i":1}`)}},
			{Kind: ContentToolUse, ToolUse: &ToolUse{ID: "2", Name: "ro_echo", Input: json.RawMessage(`{"i":2}`)}},
			{Kind: ContentToolUse, ToolUse: &ToolUse{ID: "3", Name: "ro_echo", Input: json.RawMessage(`{"i":3}`)}},
		},
	}
	res, err := ag.runTools(context.Background(), msg, "par-sess")
	require.NoError(t, err)
	require.Len(t, res, 3)
	assert.Equal(t, "1", res[0].ToolResult.ToolUseID)
	assert.Equal(t, "2", res[1].ToolResult.ToolUseID)
	assert.Equal(t, "3", res[2].ToolResult.ToolUseID)
	assert.GreaterOrEqual(t, maxSeen.Load(), int32(2))
}

func TestLoopGuard_EvictsOldestAtCapacity(t *testing.T) {
	assert.Nil(t, newLoopGuard(-1))
	g := newLoopGuard(0)
	for i := 0; i <= loopGuardCapacity+2; i++ {
		raw, err := json.Marshal(i)
		require.NoError(t, err)
		assert.False(t, g.record("tool", raw))
	}
	assert.LessOrEqual(t, len(g.counts), loopGuardCapacity)
	ensureReadOnlyInterface(&readOnlyEchoTool{name: "ro_echo"})
}
