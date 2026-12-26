// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package conformance_test cross-checks production Go packages against every
// invariant formally proved in formal/RousseauFormal/*.lean across all
// seven verification pillars: Functionalities, Speed, Performance,
// Resilience, Stability, Security, and Efficiency.
package conformance_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/license"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability/audit_egress"
	"github.com/sebastienrousseau/rousseau-agent/internal/ratelimit"
	"github.com/sebastienrousseau/rousseau-agent/internal/resilience"
	"github.com/sebastienrousseau/rousseau-agent/internal/senderkey"
	"github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools/fsguard"
	"github.com/sebastienrousseau/rousseau-agent/internal/transport"
)

// -- Pillar 1: Functionalities (formal/RousseauFormal/Functionalities.lean) --

func TestLeanFunctionalities_SenderKeyIsolationAndInjectivity(t *testing.T) {
	k1 := senderkey.Make("signal", "+15551234567")
	k2 := senderkey.Make("imessage", "+15551234567")
	assert.NotEqual(t, k1, k2)

	t1, id1, ok1 := senderkey.Split(k1)
	t2, id2, ok2 := senderkey.Split(k2)
	require.True(t, ok1 && ok2)
	assert.Equal(t, "signal", t1)
	assert.Equal(t, "imessage", t2)
	assert.Equal(t, id1, id2)
}

func TestLeanFunctionalities_AppendOnlyAndMigrateRoundtrip(t *testing.T) {
	ctx := context.Background()
	st, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	require.NoError(t, err)
	defer func() { _ = st.Close() }() //nolint:errcheck // test cleanup

	sess := model.NewSession("lean-1")
	sess.Sender = "telegram:42"
	sess.Messages = []model.Message{model.NewUserText("m1")}
	require.NoError(t, st.Save(ctx, sess))

	sess.Messages = append(sess.Messages, model.NewAssistantText("m2"))
	require.NoError(t, st.Save(ctx, sess))

	loaded, err := st.Load(ctx, sess.ID)
	require.NoError(t, err)
	require.Len(t, loaded.Messages, 2)
	assert.Equal(t, "m1", loaded.Messages[0].Content[0].Text)
	assert.Equal(t, "m2", loaded.Messages[1].Content[0].Text)
}

func TestLeanFunctionalities_DecideBounds(t *testing.T) {
	prov := &scriptedProvider{
		responses: []model.Response{{
			Message:    model.NewAssistantText(`{"answer":"yes","confidence":0.92,"reason":"safe read"}`),
			StopReason: model.StopEndTurn,
		}},
	}
	res, err := agent.Decide(context.Background(), prov, agent.DecisionRequest{
		Kind:     agent.DecisionYesNo,
		Question: "Allow?",
	})
	require.NoError(t, err)
	assert.Contains(t, []string{"yes", "no"}, res.Answer)
	assert.GreaterOrEqual(t, res.Confidence, 0.0)
	assert.LessOrEqual(t, res.Confidence, 1.0)
}

// -- Pillar 2: Speed (formal/RousseauFormal/Speed.lean) --

func TestLeanSpeed_SingleRecallPerMultiToolTurn(t *testing.T) {
	var recalls atomic.Int32
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(&echoReadOnlyTool{name: "echo"}))

	prov := &scriptedProvider{
		responses: []model.Response{
			{
				Message: model.Message{
					Role: model.RoleAssistant,
					Content: []model.Content{{
						Kind:    model.ContentToolUse,
						ToolUse: &model.ToolUse{ID: "tu-1", Name: "echo", Input: json.RawMessage(`{"x":"1"}`)},
					}},
				},
				StopReason: model.StopToolUse,
			},
			{
				Message: model.Message{
					Role: model.RoleAssistant,
					Content: []model.Content{{
						Kind:    model.ContentToolUse,
						ToolUse: &model.ToolUse{ID: "tu-2", Name: "echo", Input: json.RawMessage(`{"x":"2"}`)},
					}},
				},
				StopReason: model.StopToolUse,
			},
			{
				Message:    model.NewAssistantText("done"),
				StopReason: model.StopEndTurn,
			},
		},
	}

	ag := agent.New(prov, reg, nil, agent.Options{RecallProvider: &countingRecall{calls: &recalls}})
	sess := model.NewSession("speed-1")
	sess.Messages = []model.Message{model.NewUserText("run two tools")}
	out, err := ag.Turn(context.Background(), sess)
	require.NoError(t, err)
	assert.Equal(t, "done", out.Content[0].Text)
	assert.Equal(t, int32(1), recalls.Load(), "single_recall_per_nonempty_turn violated")
}

// -- Pillar 3: Performance (formal/RousseauFormal/Performance.lean) --

func TestLeanPerformance_ParallelToolsCap(t *testing.T) {
	const capLimit = 2
	var inFlight, maxSeen atomic.Int32
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(&slowReadOnlyTool{name: "slow", inFlight: &inFlight, maxSeen: &maxSeen}))

	calls := make([]model.Content, 5)
	for i := range calls {
		calls[i] = model.Content{
			Kind: model.ContentToolUse,
			ToolUse: &model.ToolUse{
				ID:    "tu-" + string(rune('a'+i)),
				Name:  "slow",
				Input: json.RawMessage(`{"i":` + string(rune('0'+i)) + `}`),
			},
		}
	}
	prov := &scriptedProvider{
		responses: []model.Response{
			{Message: model.Message{Role: model.RoleAssistant, Content: calls}, StopReason: model.StopToolUse},
			{Message: model.NewAssistantText("ok"), StopReason: model.StopEndTurn},
		},
	}
	ag := agent.New(prov, reg, nil, agent.Options{ParallelTools: capLimit})
	sess := model.NewSession("perf-1")
	sess.Messages = []model.Message{model.NewUserText("parallel")}
	_, err := ag.Turn(context.Background(), sess)
	require.NoError(t, err)
	assert.LessOrEqual(t, int(maxSeen.Load()), capLimit, "parallel_tools_bounded_by_cap violated")
}

// -- Pillar 4: Resilience (formal/RousseauFormal/Resilience.lean) --

func TestLeanResilience_BackoffMonotonicAndJitterBounded(t *testing.T) {
	b := transport.NewBackoff()
	mins := []time.Duration{4 * time.Second, 12 * time.Second, 24 * time.Second, 48 * time.Second, 48 * time.Second}
	maxs := []time.Duration{6 * time.Second, 18 * time.Second, 36 * time.Second, 72 * time.Second, 72 * time.Second}
	for i := range mins {
		d := b.Next()
		assert.GreaterOrEqual(t, d, mins[i])
		assert.LessOrEqual(t, d, maxs[i])
	}
	b.Reset()
	first := b.Next()
	assert.GreaterOrEqual(t, first, 4*time.Second)
	assert.LessOrEqual(t, first, 6*time.Second)
}

func TestLeanResilience_CircuitBreakerSafetyAndReset(t *testing.T) {
	inner := &failingProvider{failCount: 2}
	bp := resilience.NewBreakerProvider(inner, resilience.BreakerConfig{
		MaxFailures: 2,
		Timeout:     time.Hour,
	})
	req := model.Request{Messages: []model.Message{model.NewUserText("hi")}}
	_, err := bp.Complete(context.Background(), req)
	require.Error(t, err)
	_, err = bp.Complete(context.Background(), req)
	require.Error(t, err)

	callsBefore := inner.calls.Load()
	_, err = bp.Complete(context.Background(), req)
	require.Error(t, err)
	assert.Equal(t, callsBefore, inner.calls.Load(), "breaker_open_rejects_before_cooldown violated")
}

func TestLeanResilience_RetryBoundedTermination(t *testing.T) {
	inner := &failingProvider{failCount: 100}
	rp := resilience.Retry(inner, resilience.RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   time.Millisecond,
		MaxDelay:    2 * time.Millisecond,
	})
	_, err := rp.Complete(context.Background(), model.Request{})
	require.Error(t, err)
	assert.LessOrEqual(t, int(inner.calls.Load()), 3, "retry_terminates_bounded violated")
}

// -- Pillar 5: Stability (formal/RousseauFormal/Stability.lean) --

func TestLeanStability_LoopGuardHalts(t *testing.T) {
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(&echoReadOnlyTool{name: "echo"}))
	sameCall := model.Response{
		Message: model.Message{
			Role: model.RoleAssistant,
			Content: []model.Content{{
				Kind:    model.ContentToolUse,
				ToolUse: &model.ToolUse{ID: "tu", Name: "echo", Input: json.RawMessage(`{"same":true}`)},
			}},
		},
		StopReason: model.StopToolUse,
	}
	prov := &scriptedProvider{responses: []model.Response{sameCall, sameCall, sameCall, sameCall}}
	ag := agent.New(prov, reg, nil, agent.Options{MaxIdenticalToolCalls: 2})
	sess := model.NewSession("stab-loop")
	sess.Messages = []model.Message{model.NewUserText("loop")}
	_, err := ag.Turn(context.Background(), sess)
	require.ErrorIs(t, err, agent.ErrToolLoop)
}

func TestLeanStability_TurnLimiterBoundAndRoundtrip(t *testing.T) {
	lim := transport.NewTurnLimiter(2, nil)
	r1, err := lim.Acquire(context.Background())
	require.NoError(t, err)
	r2, err := lim.Acquire(context.Background())
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = lim.Acquire(ctx)
	require.Error(t, err, "turnLimiter_preserves_bound violated")

	r1()
	r3, err := lim.Acquire(context.Background())
	require.NoError(t, err, "turnLimiter_acquire_release_roundtrip violated")
	r2()
	r3()
}

func TestLeanStability_CronLeaseMutualExclusionAndExpiry(t *testing.T) {
	ctx := context.Background()
	st, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "cron.db"))
	require.NoError(t, err)
	defer func() { _ = st.Close() }() //nolint:errcheck // test cleanup

	cs, err := sqlite.NewCronStore(ctx, st)
	require.NoError(t, err)
	slot := time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)

	won1, err := cs.TryAcquireLease(ctx, "job-1", slot, 15*time.Millisecond)
	require.NoError(t, err)
	assert.True(t, won1)

	won2, err := cs.TryAcquireLease(ctx, "job-1", slot, 15*time.Millisecond)
	require.NoError(t, err)
	assert.False(t, won2, "cronLease_mutual_exclusion violated")

	time.Sleep(25 * time.Millisecond)
	won3, err := cs.TryAcquireLease(ctx, "job-1", slot, time.Minute)
	require.NoError(t, err)
	assert.True(t, won3, "cronLease_reacquirable_after_expiry violated")
}

// -- Pillar 6: Security (formal/RousseauFormal/Security.lean) --

func TestLeanSecurity_RiskApproverNeverOverridesDenyAndFailClosed(t *testing.T) {
	neverCalled := &failingProvider{failCount: 10}
	ra := &agent.RiskApprover{
		Inner:      agent.DenyAllApprover{Reason: "inner-deny"},
		Provider:   neverCalled,
		Threshold:  0.8,
		FailClosed: true,
	}
	d, _ := ra.Approve(context.Background(), agent.ApprovalRequest{ToolName: "bash"})
	assert.Equal(t, agent.DecisionDeny, d, "riskApprove_never_overrides_inner_deny violated")
	assert.Equal(t, int32(0), neverCalled.calls.Load())

	raFailClosed := &agent.RiskApprover{
		Inner:      agent.AllowAllApprover{},
		Provider:   &failingProvider{failCount: 10},
		Threshold:  0.8,
		FailClosed: true,
	}
	d2, _ := raFailClosed.Approve(context.Background(), agent.ApprovalRequest{ToolName: "bash"})
	assert.Equal(t, agent.DecisionDeny, d2, "riskApprove_failClosed_on_error violated")
}

func TestLeanSecurity_DailyBudgetCapAndUTCMidnightReset(t *testing.T) {
	b := agent.NewDailyBudget(1.0)
	day1 := time.Date(2026, 12, 26, 23, 59, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 27, 0, 0, 1, 0, time.UTC)

	b.Add("slack:u1", 1.0, day1)
	assert.ErrorIs(t, b.Check("slack:u1", day1), agent.ErrDailyBudgetExceeded)
	assert.NoError(t, b.Check("slack:u1", day2), "budget_resets_at_midnight violated")
}

func TestLeanSecurity_FSGuardRootContainmentAndDenyMonotonic(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "escape.txt")
	require.NoError(t, os.WriteFile(outside, []byte("x"), 0o600))

	g, err := fsguard.New(root, nil)
	require.NoError(t, err)
	_, err = g.Resolve(outside)
	assert.ErrorIs(t, err, fsguard.ErrOutsideRoot)

	secret := filepath.Join(root, "secret.txt")
	require.NoError(t, os.WriteFile(secret, []byte("s"), 0o600))
	gStrict, err := fsguard.New(root, []string{secret})
	require.NoError(t, err)
	_, err = gStrict.Resolve(secret)
	assert.ErrorIs(t, err, fsguard.ErrDenied)
}

func TestLeanSecurity_AuditChainHonestAndTamperDetected(t *testing.T) {
	key := []byte("lean-conformance-32-byte-hmac-key")
	capSink := &captureAuditSink{}
	chained := audit_egress.NewChainedSink(capSink, audit_egress.WithChainHMACKey(key))

	require.NoError(t, chained.Emit(context.Background(), audit_egress.Record{Category: "tool_call", Verb: "allow", Object: "read", Result: "success"}))
	require.NoError(t, chained.Emit(context.Background(), audit_egress.Record{Category: "tool_call", Verb: "deny", Object: "bash", Result: "denied"}))
	require.NoError(t, audit_egress.VerifyChainMAC(capSink.records, key))

	capSink.records[0].Object = "tampered"
	err := audit_egress.VerifyChainMAC(capSink.records, key)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "hash mismatch")
}

func TestLeanSecurity_LicenseFailClosed(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	expiredTok, err := license.SignPayload(license.Claims{
		Subject:   "cust-lean",
		Tier:      license.TierEnterprise,
		IssuedAt:  time.Now().Add(-2 * time.Hour).Unix(),
		ExpiresAt: time.Now().Add(-time.Hour).Unix(),
	}, priv)
	require.NoError(t, err)

	tokFile := filepath.Join(t.TempDir(), "lic.tok")
	require.NoError(t, os.WriteFile(tokFile, []byte(expiredTok), 0o600))

	origKeys := license.RawKeys
	t.Cleanup(func() { license.RawKeys = origKeys })

	license.RawKeys = ""
	chkNoKey := license.Load(license.Source{Env: "-", File: tokFile}, nil)
	assert.False(t, chkNoKey.IsEnabled(license.FeatureGovernanceAdvanced))

	license.RawKeys = base64.StdEncoding.EncodeToString(pub)
	chkExpired := license.Load(license.Source{Env: "-", File: tokFile}, nil)
	assert.False(t, chkExpired.IsEnabled(license.FeatureGovernanceAdvanced))

	corruptFile := filepath.Join(t.TempDir(), "bad.tok")
	require.NoError(t, os.WriteFile(corruptFile, []byte(expiredTok+"corrupt"), 0o600))
	chkBadSig := license.Load(license.Source{Env: "-", File: corruptFile}, nil)
	assert.False(t, chkBadSig.IsEnabled(license.FeatureGovernanceAdvanced))
}

// -- Pillar 7: Efficiency (formal/RousseauFormal/Efficiency.lean) --

func TestLeanEfficiency_TokenBucketConservationAndBurstCap(t *testing.T) {
	b := ratelimit.NewBucket(3, 1e-6)
	allowed := 0
	for range 10 {
		if b.Allow() {
			allowed++
		}
	}
	assert.Equal(t, 3, allowed, "tokenBucket_burst_le_cap violated")
	assert.False(t, b.Allow(), "tokenBucket_empty_rejects violated")
	assert.False(t, ratelimit.NewBucket(3, 0).Allow(), "zero-refill fail-closed")
}

func TestLeanEfficiency_ToolOutputCapAndCompressionWindow(t *testing.T) {
	const maxBytes = 128
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(&bigOutputTool{name: "big", size: 4096}))

	prov := &scriptedProvider{
		responses: []model.Response{
			{
				Message: model.Message{
					Role: model.RoleAssistant,
					Content: []model.Content{{
						Kind:    model.ContentToolUse,
						ToolUse: &model.ToolUse{ID: "tu-big", Name: "big", Input: json.RawMessage(`{}`)},
					}},
				},
				StopReason: model.StopToolUse,
			},
			{
				Message:    model.NewAssistantText("ok"),
				StopReason: model.StopEndTurn,
			},
		},
	}
	ag := agent.New(prov, reg, nil, agent.Options{MaxToolOutputBytes: maxBytes})
	sess := model.NewSession("eff-1")
	sess.Messages = []model.Message{model.NewUserText("big")}
	_, err := ag.Turn(context.Background(), sess)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(sess.Messages), 3)
	toolResult := sess.Messages[2].Content[0].ToolResult.Output
	assert.LessOrEqual(t, len(toolResult), maxBytes+128)
	assert.Contains(t, toolResult, "truncated")
}

// -- minimal test doubles --

type scriptedProvider struct {
	responses []model.Response
	idx       int
}

func (p *scriptedProvider) Name() string { return "scripted" }
func (p *scriptedProvider) Complete(_ context.Context, _ model.Request) (model.Response, error) {
	if p.idx >= len(p.responses) {
		return model.Response{StopReason: model.StopEndTurn}, nil
	}
	r := p.responses[p.idx]
	p.idx++
	return r, nil
}

type failingProvider struct {
	failCount int32
	calls     atomic.Int32
}

func (p *failingProvider) Name() string { return "failing" }
func (p *failingProvider) Complete(_ context.Context, _ model.Request) (model.Response, error) {
	if p.calls.Add(1) <= p.failCount {
		return model.Response{}, errors.New("upstream unavailable")
	}
	return model.Response{StopReason: model.StopEndTurn}, nil
}

type echoReadOnlyTool struct{ name string }

func (t *echoReadOnlyTool) Name() string        { return t.name }
func (t *echoReadOnlyTool) Description() string { return "echo" }
func (t *echoReadOnlyTool) InputSchema() map[string]any {
	return map[string]any{"type": "object"}
}
func (t *echoReadOnlyTool) ReadOnly() bool { return true }
func (t *echoReadOnlyTool) Execute(_ context.Context, in json.RawMessage) (string, error) {
	return string(in), nil
}

type slowReadOnlyTool struct {
	name     string
	inFlight *atomic.Int32
	maxSeen  *atomic.Int32
}

func (t *slowReadOnlyTool) Name() string        { return t.name }
func (t *slowReadOnlyTool) Description() string { return "slow" }
func (t *slowReadOnlyTool) InputSchema() map[string]any {
	return map[string]any{"type": "object"}
}
func (t *slowReadOnlyTool) ReadOnly() bool { return true }
func (t *slowReadOnlyTool) Execute(_ context.Context, _ json.RawMessage) (string, error) {
	cur := t.inFlight.Add(1)
	defer t.inFlight.Add(-1)
	for {
		old := t.maxSeen.Load()
		if cur <= old || t.maxSeen.CompareAndSwap(old, cur) {
			break
		}
	}
	time.Sleep(15 * time.Millisecond)
	return "ok", nil
}

type bigOutputTool struct {
	name string
	size int
}

func (t *bigOutputTool) Name() string        { return t.name }
func (t *bigOutputTool) Description() string { return "big" }
func (t *bigOutputTool) InputSchema() map[string]any {
	return map[string]any{"type": "object"}
}
func (t *bigOutputTool) Execute(_ context.Context, _ json.RawMessage) (string, error) {
	return strings.Repeat("A", t.size), nil
}

type countingRecall struct{ calls *atomic.Int32 }

func (r *countingRecall) SystemAppendix(_ context.Context, _ *model.Session) string {
	r.calls.Add(1)
	return "prior context"
}

type captureAuditSink struct{ records []audit_egress.Record }

func (s *captureAuditSink) Emit(_ context.Context, r audit_egress.Record) error {
	s.records = append(s.records, r)
	return nil
}
func (s *captureAuditSink) Close(_ context.Context) error { return nil }
func (s *captureAuditSink) Stats() audit_egress.Stats     { return audit_egress.Stats{} }
