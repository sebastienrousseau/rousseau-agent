//go:build !no_postgres

// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/auth/sso"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
)

func TestSQLMock_AuditChainJIDTurnsAndSessionCache(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	st, mock := newMockStore(t)

	// AuditChainState
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS audit_chain_state").WillReturnError(boom)
	_, err := NewAuditChainState(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS audit_chain_state").WillReturnResult(sqlmock.NewResult(0, 0))
	ac, err := NewAuditChainState(ctx, st)
	require.NoError(t, err)

	mock.ExpectQuery("SELECT last_sequence").WillReturnError(sql.ErrNoRows)
	seq, h, err := ac.Load(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(0), seq)
	assert.Empty(t, h)

	mock.ExpectQuery("SELECT last_sequence").WillReturnError(boom)
	_, _, err = ac.Load(ctx)
	require.Error(t, err)

	mock.ExpectQuery("SELECT last_sequence").WillReturnRows(sqlmock.NewRows([]string{"s", "h"}).AddRow(int64(-1), "bad"))
	seq, h, err = ac.Load(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(0), seq)
	assert.Empty(t, h)

	mock.ExpectQuery("SELECT last_sequence").WillReturnRows(sqlmock.NewRows([]string{"s", "h"}).AddRow(int64(7), "abc"))
	seq, h, err = ac.Load(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(7), seq)
	assert.Equal(t, "abc", h)

	mock.ExpectExec("INSERT INTO audit_chain_state").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, ac.Save(ctx, 8, "def"))
	mock.ExpectExec("INSERT INTO audit_chain_state").WillReturnError(boom)
	require.Error(t, ac.Save(ctx, 8, "def"))

	// JIDMap
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS jid_sessions").WillReturnError(boom)
	_, err = NewJIDMap(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS jid_sessions").WillReturnResult(sqlmock.NewResult(0, 0))
	jm, err := NewJIDMap(ctx, st)
	require.NoError(t, err)

	mock.ExpectQuery("SELECT session_id FROM jid_sessions").WillReturnError(sql.ErrNoRows)
	_, ok, err := jm.Get(ctx, "j1")
	require.NoError(t, err)
	assert.False(t, ok)

	mock.ExpectQuery("SELECT session_id FROM jid_sessions").WillReturnError(boom)
	_, _, err = jm.Get(ctx, "j1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT session_id FROM jid_sessions").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	sid, ok, err := jm.Get(ctx, "j1")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "s1", sid)

	mock.ExpectExec("INSERT INTO jid_sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, jm.Put(ctx, "j1", "s1"))
	mock.ExpectExec("INSERT INTO jid_sessions").WillReturnError(boom)
	require.Error(t, jm.Put(ctx, "j1", "s1"))

	// TurnJournal
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS turns_inflight").WillReturnError(boom)
	_, err = NewTurnJournal(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS turns_inflight").WillReturnResult(sqlmock.NewResult(0, 0))
	tj, err := NewTurnJournal(ctx, st)
	require.NoError(t, err)

	mock.ExpectExec("INSERT INTO turns_inflight").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, tj.Begin(ctx, "slack", "u1", strings.Repeat("x", 150)))
	mock.ExpectExec("INSERT INTO turns_inflight").WillReturnError(boom)
	require.Error(t, tj.Begin(ctx, "slack", "u1", "hi"))

	mock.ExpectExec("DELETE FROM turns_inflight").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, tj.End(ctx, "slack", "u1"))
	mock.ExpectExec("DELETE FROM turns_inflight").WillReturnError(boom)
	require.Error(t, tj.End(ctx, "slack", "u1"))

	now := time.Now().UTC()
	mock.ExpectBegin().WillReturnError(boom)
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT sender, preview").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT sender, preview").WillReturnRows(sqlmock.NewRows([]string{"s", "p", "a"}).AddRow(nil, "p", now))
	mock.ExpectRollback()
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT sender, preview").WillReturnRows(sqlmock.NewRows([]string{"s", "p", "a"}).AddRow("u1", "p", now).RowError(0, boom))
	mock.ExpectRollback()
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT sender, preview").WillReturnRows(sqlmock.NewRows([]string{"s", "p", "a"}).AddRow("u1", "p", now))
	mock.ExpectExec("DELETE FROM turns_inflight").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT sender, preview").WillReturnRows(sqlmock.NewRows([]string{"s", "p", "a"}).AddRow("u1", "p", now))
	mock.ExpectExec("DELETE FROM turns_inflight").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	its, err := tj.TakeInterrupted(ctx, "slack")
	require.NoError(t, err)
	require.Len(t, its, 1)

	// ClaudeSessionCache
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS claude_sessions").WillReturnError(boom)
	_, err = NewClaudeSessionCache(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS claude_sessions").WillReturnResult(sqlmock.NewResult(0, 0))
	cc, err := NewClaudeSessionCache(ctx, st)
	require.NoError(t, err)

	mock.ExpectQuery("SELECT 1 FROM claude_sessions").WillReturnError(sql.ErrNoRows)
	assert.False(t, cc.IsKnown("c1"))
	mock.ExpectQuery("SELECT 1 FROM claude_sessions").WillReturnError(boom)
	assert.False(t, cc.IsKnown("c1"))
	mock.ExpectQuery("SELECT 1 FROM claude_sessions").WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	assert.True(t, cc.IsKnown("c1"))
	assert.True(t, cc.IsKnown("c1")) // hot cache hit

	mock.ExpectExec("INSERT INTO claude_sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	cc.Remember("c2")
	mock.ExpectExec("INSERT INTO claude_sessions").WillReturnError(boom)
	cc.Remember("c3")
	mock.ExpectExec("DELETE FROM claude_sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	cc.Forget("c2")
	mock.ExpectExec("DELETE FROM claude_sessions").WillReturnError(boom)
	cc.Forget("c3")
}

func TestSQLMock_SSOCronAndReliability(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	st, mock := newMockStore(t)
	now := time.Now().UTC()

	// SSOBindings
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS sso_bindings").WillReturnError(boom)
	_, err := NewSSOBindings(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS sso_bindings").WillReturnResult(sqlmock.NewResult(0, 0))
	sb, err := NewSSOBindings(ctx, st)
	require.NoError(t, err)

	mock.ExpectExec("INSERT INTO sso_bindings").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, sb.Bind(ctx, "slack", "u1", sso.Identity{Subject: "sub1"}, now.Add(time.Hour)))
	mock.ExpectExec("INSERT INTO sso_bindings").WillReturnError(boom)
	require.Error(t, sb.Bind(ctx, "slack", "u1", sso.Identity{Subject: "sub1"}, now.Add(time.Hour)))

	mock.ExpectQuery("SELECT identity FROM sso_bindings").WillReturnError(sql.ErrNoRows)
	_, ok, err := sb.Lookup(ctx, "slack", "u1")
	require.NoError(t, err)
	assert.False(t, ok)

	mock.ExpectQuery("SELECT identity FROM sso_bindings").WillReturnError(boom)
	_, _, err = sb.Lookup(ctx, "slack", "u1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT identity FROM sso_bindings").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow([]byte("{bad")))
	_, _, err = sb.Lookup(ctx, "slack", "u1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT identity FROM sso_bindings").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow([]byte(`{"subject":"sub1"}`)))
	id, ok, err := sb.Lookup(ctx, "slack", "u1")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "sub1", id.Subject)

	mock.ExpectExec("DELETE FROM sso_bindings").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, sb.Unbind(ctx, "slack", "u1"))
	mock.ExpectExec("DELETE FROM sso_bindings").WillReturnError(boom)
	require.Error(t, sb.Unbind(ctx, "slack", "u1"))

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(3))
	n, err := sb.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 3, n)
	mock.ExpectQuery("SELECT COUNT").WillReturnError(boom)
	_, err = sb.Count(ctx)
	require.Error(t, err)

	mock.ExpectExec("DELETE FROM sso_spent_tokens").WillReturnError(boom)
	_, err = sb.Spend(ctx, "tok", now.Add(time.Hour))
	require.Error(t, err)
	mock.ExpectExec("DELETE FROM sso_spent_tokens").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO sso_spent_tokens").WillReturnError(boom)
	_, err = sb.Spend(ctx, "tok", now.Add(time.Hour))
	require.Error(t, err)
	mock.ExpectExec("DELETE FROM sso_spent_tokens").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO sso_spent_tokens").WillReturnResult(sqlmock.NewErrorResult(boom))
	_, err = sb.Spend(ctx, "tok", now.Add(time.Hour))
	require.Error(t, err)
	mock.ExpectExec("DELETE FROM sso_spent_tokens").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO sso_spent_tokens").WillReturnResult(sqlmock.NewResult(0, 1))
	fresh, err := sb.Spend(ctx, "tok", now.Add(time.Hour))
	require.NoError(t, err)
	assert.True(t, fresh)

	// CronStore
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS cron_jobs").WillReturnError(boom)
	_, err = NewCronStore(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS cron_jobs").WillReturnResult(sqlmock.NewResult(0, 0))
	cs, err := NewCronStore(ctx, st)
	require.NoError(t, err)

	require.Error(t, cs.Put(ctx, CronJob{}))
	mock.ExpectExec("INSERT INTO cron_jobs").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, cs.Put(ctx, CronJob{ID: "j1", Name: "n1", CronExpr: "* * * * *", Prompt: "hi"}))

	mock.ExpectQuery("SELECT id, name").WillReturnError(boom)
	_, err = cs.List(ctx)
	require.Error(t, err)
	mock.ExpectQuery("SELECT id, name").WillReturnRows(sqlmock.NewRows([]string{"id", "n", "e", "p", "d", "en", "c", "l", "nx"}).AddRow(nil, "n", "*", "p", "", true, now, nil, nil))
	_, err = cs.List(ctx)
	require.Error(t, err)
	mock.ExpectQuery("SELECT id, name").WillReturnRows(sqlmock.NewRows([]string{"id", "n", "e", "p", "d", "en", "c", "l", "nx"}).AddRow("j1", "n1", "*", "p", "d", true, now, now, now))
	jobs, err := cs.List(ctx)
	require.NoError(t, err)
	require.Len(t, jobs, 1)

	mock.ExpectExec("DELETE FROM cron_jobs").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, cs.Delete(ctx, "j1"))
	mock.ExpectExec("UPDATE cron_jobs SET enabled").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, cs.SetEnabled(ctx, "j1", false))
	mock.ExpectExec("UPDATE cron_jobs SET last_run_at").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, cs.RecordRun(ctx, "j1", now))
	require.NoError(t, cs.SetNextRun(ctx, "j1", time.Time{}))
	mock.ExpectExec("UPDATE cron_jobs SET next_run_at").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, cs.SetNextRun(ctx, "j1", now))

	mock.ExpectExec("INSERT INTO cron_leases").WillReturnError(boom)
	_, err = cs.TryAcquireLease(ctx, "j1", now, time.Minute)
	require.Error(t, err)
	mock.ExpectExec("INSERT INTO cron_leases").WillReturnResult(sqlmock.NewResult(0, 1))
	won, err := cs.TryAcquireLease(ctx, "j1", now, time.Minute)
	require.NoError(t, err)
	assert.True(t, won)

	// ReliabilitySampleStore
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS reliability_samples").WillReturnError(boom)
	_, err = NewReliabilitySampleStore(ctx, st, nil)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS reliability_samples").WillReturnResult(sqlmock.NewResult(0, 0))
	rs, err := NewReliabilitySampleStore(ctx, st, nil)
	require.NoError(t, err)

	var nilRS *ReliabilitySampleStore
	nilRS.Record(reliability.Sample{})
	mock.ExpectExec("INSERT INTO reliability_samples").WillReturnResult(sqlmock.NewResult(0, 1))
	rs.Record(reliability.Sample{Dimension: reliability.DimSafety, SubMetric: "turn", Value: 1})
	mock.ExpectExec("INSERT INTO reliability_samples").WillReturnError(boom)
	rs.Record(reliability.Sample{Dimension: reliability.DimSafety, SubMetric: "turn", Value: 1})

	mock.ExpectQuery("SELECT at, dimension").WillReturnError(boom)
	_, err = rs.LoadSince(ctx, now.Add(-time.Hour))
	require.Error(t, err)
	mock.ExpectQuery("SELECT at, dimension").WillReturnRows(sqlmock.NewRows([]string{"a", "d", "s", "v", "sid", "b", "m"}).AddRow(now, "safety", "turn", "bad-f", "", "", ""))
	_, err = rs.LoadSince(ctx, now.Add(-time.Hour))
	require.Error(t, err)
	mock.ExpectQuery("SELECT at, dimension").WillReturnRows(
		sqlmock.NewRows([]string{"a", "d", "s", "v", "sid", "b", "m"}).
			AddRow(now, "safety", "turn", 1.0, "s1", "b1", `{"k":"v"}`).
			AddRow(now, "safety", "turn", 0.5, "s2", "b1", `{bad-json`))
	samples, err := rs.LoadSince(ctx, now.Add(-time.Hour))
	require.NoError(t, err)
	require.Len(t, samples, 2)
	mock.ExpectQuery("SELECT at, dimension").WillReturnRows(
		sqlmock.NewRows([]string{"a", "d", "s", "v", "sid", "b", "m"}).AddRow(now, "safety", "turn", 1.0, "", "", "{}").RowError(0, boom))
	_, err = rs.LoadSince(ctx, now.Add(-time.Hour))
	require.Error(t, err)

	mock.ExpectExec("DELETE FROM reliability_samples").WillReturnError(boom)
	_, err = rs.PruneBefore(ctx, now)
	require.Error(t, err)
	mock.ExpectExec("DELETE FROM reliability_samples").WillReturnResult(sqlmock.NewResult(0, 2))
	pruned, err := rs.PruneBefore(ctx, now)
	require.NoError(t, err)
	assert.Equal(t, int64(2), pruned)
}

func TestSQLMock_OAuthCostsSearchListBySenderAndMessages(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	st, mock := newMockStore(t)
	now := time.Now().UTC()

	// OAuthTokens
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS oauth_tokens").WillReturnError(boom)
	_, err := NewOAuthTokens(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS oauth_tokens").WillReturnResult(sqlmock.NewResult(0, 0))
	oa, err := NewOAuthTokens(ctx, st)
	require.NoError(t, err)

	mock.ExpectExec("INSERT INTO oauth_tokens").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, oa.Put(ctx, "gh", "a1", []byte("ct")))
	mock.ExpectExec("INSERT INTO oauth_tokens").WillReturnError(boom)
	require.Error(t, oa.Put(ctx, "gh", "a1", []byte("ct")))

	mock.ExpectQuery("SELECT ciphertext FROM oauth_tokens").WillReturnError(sql.ErrNoRows)
	_, ok, err := oa.Get(ctx, "gh", "a1")
	require.NoError(t, err)
	assert.False(t, ok)
	mock.ExpectQuery("SELECT ciphertext FROM oauth_tokens").WillReturnError(boom)
	_, _, err = oa.Get(ctx, "gh", "a1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT ciphertext FROM oauth_tokens").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow([]byte("ct")))
	ct, ok, err := oa.Get(ctx, "gh", "a1")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, []byte("ct"), ct)

	mock.ExpectExec("DELETE FROM oauth_tokens").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, oa.Delete(ctx, "gh", "a1"))
	mock.ExpectExec("DELETE FROM oauth_tokens").WillReturnError(boom)
	require.Error(t, oa.Delete(ctx, "gh", "a1"))

	mock.ExpectQuery("SELECT provider, account_id, updated_at").WillReturnError(boom)
	_, err = oa.List(ctx)
	require.Error(t, err)
	mock.ExpectQuery("SELECT provider, account_id, updated_at").WillReturnRows(sqlmock.NewRows([]string{"p", "a", "u"}).AddRow(nil, "a1", now))
	_, err = oa.List(ctx)
	require.Error(t, err)
	mock.ExpectQuery("SELECT provider, account_id, updated_at").WillReturnRows(sqlmock.NewRows([]string{"p", "a", "u"}).AddRow("gh", "a1", now))
	list, err := oa.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)

	mock.ExpectQuery("SELECT provider, account_id, ciphertext").WillReturnError(boom)
	require.Error(t, oa.Iterate(ctx, func(string, string, []byte) error { return nil }))
	mock.ExpectQuery("SELECT provider, account_id, ciphertext").WillReturnRows(sqlmock.NewRows([]string{"p", "a", "c"}).AddRow(nil, "a1", []byte("x")))
	require.Error(t, oa.Iterate(ctx, func(string, string, []byte) error { return nil }))
	mock.ExpectQuery("SELECT provider, account_id, ciphertext").WillReturnRows(sqlmock.NewRows([]string{"p", "a", "c"}).AddRow("gh", "a1", []byte("x")))
	require.Error(t, oa.Iterate(ctx, func(string, string, []byte) error { return boom }))
	mock.ExpectQuery("SELECT provider, account_id, ciphertext").WillReturnRows(sqlmock.NewRows([]string{"p", "a", "c"}).AddRow("gh", "a1", []byte("x")))
	require.NoError(t, oa.Iterate(ctx, func(string, string, []byte) error { return nil }))

	// SessionCostStore
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS session_costs").WillReturnError(boom)
	_, err = NewSessionCostStore(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS session_costs").WillReturnResult(sqlmock.NewResult(0, 0))
	sc, err := NewSessionCostStore(ctx, st)
	require.NoError(t, err)

	mock.ExpectExec("INSERT INTO session_costs").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, sc.Record(ctx, CostRecord{SessionID: "s1"}))
	mock.ExpectExec("INSERT INTO session_costs").WillReturnError(boom)
	require.Error(t, sc.Record(ctx, CostRecord{SessionID: "s1"}))
	mock.ExpectExec("INSERT INTO session_costs").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, sc.Record(ctx, CostRecord{SessionID: "s1", At: now}))
	mock.ExpectExec("INSERT INTO session_costs").WillReturnError(boom)
	require.Error(t, sc.Record(ctx, CostRecord{SessionID: "s1", At: now}))

	mock.ExpectQuery("SELECT COALESCE").WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f"}).AddRow(10, 20, 0, 0, 0.5, 1))
	sum, err := sc.SumBySession(ctx, "s1", time.Hour)
	require.NoError(t, err)
	assert.Equal(t, 1, sum.CompletionCount)
	mock.ExpectQuery("SELECT COALESCE").WillReturnError(boom)
	_, err = sc.SumBySession(ctx, "s1", 0)
	require.Error(t, err)

	mock.ExpectQuery("SELECT session_id").WillReturnError(boom)
	_, err = sc.TopSessions(ctx, time.Hour, 0)
	require.Error(t, err)
	mock.ExpectQuery("SELECT session_id").WillReturnRows(sqlmock.NewRows([]string{"s", "c", "i", "o", "r", "w", "n"}).AddRow(nil, 1.0, 1, 1, 0, 0, 1))
	_, err = sc.TopSessions(ctx, 0, 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT session_id").WillReturnRows(sqlmock.NewRows([]string{"s", "c", "i", "o", "r", "w", "n"}).AddRow("s1", 1.0, 1, 1, 0, 0, 1).RowError(0, boom))
	_, err = sc.TopSessions(ctx, 0, 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT session_id").WillReturnRows(sqlmock.NewRows([]string{"s", "c", "i", "o", "r", "w", "n"}).AddRow("s1", 1.0, 1, 1, 0, 0, 1))
	tops, err := sc.TopSessions(ctx, time.Hour, 5)
	require.NoError(t, err)
	require.Len(t, tops, 1)

	// Search + EnsureSearch + RecentSessions
	mock.ExpectExec("ALTER TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
	require.NoError(t, st.EnsureSearch(ctx))
	mock.ExpectExec("ALTER TABLE sessions").WillReturnError(boom)
	require.Error(t, st.EnsureSearch(ctx))

	hits, err := st.SearchBySender(ctx, "", "hi", SearchOptions{})
	require.NoError(t, err)
	assert.Nil(t, hits)

	mock.ExpectQuery("WITH hits AS").WillReturnError(boom)
	_, err = st.SearchScoped(ctx, "slack:u1", "hi", SearchOptions{})
	require.Error(t, err)
	mock.ExpectQuery("WITH hits AS").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "sn", "u", "r"}).AddRow(nil, "t", "sn", now, 1.0))
	_, err = st.SearchBySender(ctx, "slack:u1", "hi", SearchOptions{})
	require.Error(t, err)
	mock.ExpectQuery("WITH hits AS").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "sn", "u", "r"}).AddRow("s1", "t", "sn", now, 1.0).RowError(0, boom))
	_, err = st.Search(ctx, "hi", SearchOptions{})
	require.Error(t, err)
	mock.ExpectQuery("WITH hits AS").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "sn", "u", "r"}).AddRow("s1", "t", "sn", now, 1.0))
	hits, err = st.Search(ctx, "hi", SearchOptions{})
	require.NoError(t, err)
	require.Len(t, hits, 1)

	mock.ExpectQuery("SELECT id, title, message_count").WillReturnError(boom)
	_, err = st.RecentSessions(ctx, 0)
	require.Error(t, err)
	mock.ExpectQuery("SELECT id, title, message_count").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "m", "u"}).AddRow("s1", "t", 0, now))
	mock.ExpectQuery("SELECT payload, head").WillReturnError(boom)
	_, err = st.RecentSessions(ctx, 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT id, title, message_count").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "m", "u"}).AddRow("s1", "t", 0, now))
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}))
	recent, err := st.RecentSessions(ctx, 5)
	require.NoError(t, err)
	require.Len(t, recent, 1)

	// ListBySender
	sums, err := st.ListBySender(ctx, "", 5)
	require.NoError(t, err)
	assert.Nil(t, sums)
	mock.ExpectQuery("SELECT id, title, message_count").WillReturnError(boom)
	_, err = st.ListBySender(ctx, "slack:u1", 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT id, title, message_count").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "m", "u"}).AddRow(nil, "t", 1, now))
	_, err = st.ListBySender(ctx, "slack:u1", 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT id, title, message_count").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "m", "u"}).AddRow("s1", "t", 1, now).RowError(0, boom))
	_, err = st.ListBySender(ctx, "slack:u1", 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT id, title, message_count").WillReturnRows(sqlmock.NewRows([]string{"id", "t", "m", "u"}).AddRow("s1", "t", 1, now))
	sums, err = st.ListBySender(ctx, "slack:u1", 5)
	require.NoError(t, err)
	require.Len(t, sums, 1)

	// Messages: storedHashes + Save rewrite/errors + ensureVersion errors.
	mock.ExpectQuery("SELECT seq, hash").WillReturnError(boom)
	_, _, err = storedHashes(ctx, st.db, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT seq, hash").WillReturnRows(sqlmock.NewRows([]string{"s", "h"}).AddRow("bad", "h"))
	_, _, err = storedHashes(ctx, st.db, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT seq, hash").WillReturnRows(sqlmock.NewRows([]string{"s", "h"}).AddRow(0, "h").RowError(0, boom))
	_, _, err = storedHashes(ctx, st.db, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT seq, hash").WillReturnRows(sqlmock.NewRows([]string{"s", "h"}).AddRow(0, "h1"))
	seqs, hashes, err := storedHashes(ctx, st.db, "s1")
	require.NoError(t, err)
	assert.Equal(t, []int64{0}, seqs)
	assert.Equal(t, []string{"h1"}, hashes)

	// Save: rewrite branch + append error + commit error.
	sess := model.NewSession("s1")
	sess.Messages = []model.Message{model.NewUserText("hello")}
	mock.ExpectBegin()
	mock.ExpectExec("SELECT pg_advisory_xact_lock").WillReturnError(boom)
	mock.ExpectRollback()
	require.Error(t, st.Save(ctx, sess))

	mock.ExpectBegin()
	mock.ExpectExec("SELECT pg_advisory_xact_lock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT message_count").WillReturnRows(sqlmock.NewRows([]string{"c", "b", "n", "v"}).AddRow(1, 0, 1, "different-hash"))
	mock.ExpectQuery("SELECT seq, hash").WillReturnRows(sqlmock.NewRows([]string{"s", "h"}).AddRow(0, "old-hash"))
	mock.ExpectExec("UPDATE sessions SET").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO session_messages").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	require.NoError(t, st.Save(ctx, sess))

	mock.ExpectBegin()
	mock.ExpectExec("SELECT pg_advisory_xact_lock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT message_count").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO session_messages").WillReturnError(boom)
	mock.ExpectRollback()
	require.Error(t, st.Save(ctx, sess))

	// ensureVersion: version>schemaVersion, v==schemaVersion error, readVersion error, setVersion error.
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS rousseau_schema").WillReturnError(boom)
	require.Error(t, st.ensureVersion(ctx))
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS rousseau_schema").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(99))
	require.Error(t, st.ensureVersion(ctx))
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS rousseau_schema").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(schemaVersion))
	mock.ExpectExec("ALTER TABLE sessions").WillReturnError(boom)
	require.Error(t, st.ensureVersion(ctx))
	mock.ExpectExec("INSERT INTO rousseau_schema").WillReturnError(boom)
	require.Error(t, setVersion(ctx, st.db, schemaVersion))
}
