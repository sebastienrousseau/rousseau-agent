package agent

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
)

func TestDailyBudget_EnforcesAndResetsAtMidnight(t *testing.T) {
	b := NewDailyBudget(1.00)
	day1 := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	day2 := day1.Add(24 * time.Hour)

	require.NoError(t, b.Check("alice", day1))
	assert.InDelta(t, 0.60, b.Add("alice", 0.60, day1), 1e-9)
	require.NoError(t, b.Check("alice", day1))
	assert.InDelta(t, 1.05, b.Add("alice", 0.45, day1), 1e-9)

	err := b.Check("alice", day1)
	require.ErrorIs(t, err, ErrDailyBudgetExceeded)
	require.NoError(t, b.Check("bob", day1))
	require.NoError(t, b.Check("alice", day2))
	assert.InDelta(t, 0.25, b.Add("alice", 0.25, day2), 1e-9)
}

func TestDailyBudget_DisabledWhenZeroOrNil(t *testing.T) {
	now := time.Now()
	var nilBudget *DailyBudget
	require.NoError(t, nilBudget.Check("alice", now))
	assert.Equal(t, 0.0, nilBudget.Add("alice", 5.0, now))

	zero := NewDailyBudget(0)
	zero.Add("alice", 100.0, now)
	require.NoError(t, zero.Check("alice", now))
}

func TestAgentTurn_EnforcesDailyBudgetPerSender(t *testing.T) {
	prov := &scriptedProvider{
		script: []Response{
			{
				Model:      "claude-sonnet-4-6",
				Message:    NewAssistantText("first"),
				StopReason: StopEndTurn,
				Usage:      Usage{InputTokens: 100_000, OutputTokens: 50_000},
			},
			{
				Model:      "claude-sonnet-4-6",
				Message:    NewAssistantText("second"),
				StopReason: StopEndTurn,
				Usage:      Usage{InputTokens: 100, OutputTokens: 50},
			},
		},
	}
	budget := NewDailyBudget(0.50)
	ag := New(prov, tools.NewRegistry(), silentLogger(), Options{DailyBudget: budget})

	sess := NewSession("budget-test")
	sess.Sender = "whatsapp:alice"
	sess.Append(NewUserText("hello"))

	_, err := ag.Turn(context.Background(), sess)
	require.NoError(t, err)

	// Second turn by the same sender exceeds the $0.50 ceiling.
	sess.Append(NewUserText("again"))
	_, err = ag.Turn(context.Background(), sess)
	require.ErrorIs(t, err, ErrDailyBudgetExceeded)

	// A different sender (or session ID fallback) is unaffected.
	other := NewSession("budget-other")
	other.Append(NewUserText("hi"))
	_, err = ag.Turn(context.Background(), other)
	require.NoError(t, err)
}
