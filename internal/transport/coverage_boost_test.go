// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package transport

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/agent/approval"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/sso"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/state"
	"github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

func TestDefaultBackoff_NilAndExisting(t *testing.T) {
	fresh := DefaultBackoff(nil)
	require.NotNil(t, fresh)
	existing := NewBackoff()
	assert.Same(t, existing, DefaultBackoff(existing))
}

func TestInflight_NilAndLiveDo(t *testing.T) {
	var ran atomic.Int32
	var nilInf *Inflight
	nilInf.Do(func() { ran.Add(1) })
	nilInf.Wait()
	assert.Equal(t, int32(1), ran.Load())

	var live Inflight
	live.Do(func() { ran.Add(1) })
	live.Wait()
	assert.Equal(t, int32(2), ran.Load())
}

func TestTurnLimiterAndTimeout_EdgeCases(t *testing.T) {
	assert.Nil(t, NewTurnLimiter(0, nil))
	var nilLim *TurnLimiter
	rel, err := nilLim.Acquire(context.Background())
	require.NoError(t, err)
	rel()

	base := HandlerFunc(func(ctx context.Context, _ IncomingMessage) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	assert.NotNil(t, WithTurnTimeout(base, 0, nil))
	wrapped := WithTurnTimeout(base, 15*time.Millisecond, nil)
	reply, err := wrapped.Handle(context.Background(), IncomingMessage{From: "u1"})
	require.NoError(t, err)
	assert.Contains(t, reply, "ran longer than")
}

func TestRouter_IsSyncCommandAndHelpers(t *testing.T) {
	r := &Router{}
	assert.False(t, r.IsSyncCommand(IncomingMessage{Body: "hello"}))
	assert.True(t, r.IsSyncCommand(IncomingMessage{Body: "/version"}))
	assert.False(t, r.IsSyncCommand(IncomingMessage{Body: "/not-a-sync-cmd"}))
	assert.False(t, r.IsSyncCommand(IncomingMessage{Body: "   "}))

	assert.Equal(t, "short", shortSessionID("short"))
	assert.Equal(t, "12345678", shortSessionID("1234567890"))
	assert.Equal(t, "", truncatePreview("   \n\t ", 10))
	assert.Equal(t, "hello…", truncatePreview("hello world", 5))

	rec := approval.PendingRecord{
		Votes: map[string]approval.Verdict{
			"alice": approval.VerdictApprove,
			"bob":   approval.VerdictDeny,
			"carol": approval.VerdictApprove,
		},
	}
	assert.Equal(t, 2, countApprovals(rec))
}

func TestRouter_HandleApprovalCommandEdges(t *testing.T) {
	mgr := approval.NewPendingManager(nil)
	r := &Router{approvals: mgr, logger: slog.Default()}

	_, ok := r.handleApprovalCommand(context.Background(), IncomingMessage{Body: "plain"})
	assert.False(t, ok)
	_, ok = r.handleApprovalCommand(context.Background(), IncomingMessage{Body: "/unknown"})
	assert.False(t, ok)

	out, ok := r.handleApprovalCommand(context.Background(), IncomingMessage{Body: "/pending"})
	assert.True(t, ok)
	assert.Contains(t, out, "no pending approvals")

	out, ok = r.handleApprovalCommand(context.Background(), IncomingMessage{Body: "/approve onlyone"})
	assert.True(t, ok)
	assert.Contains(t, out, "usage: /approve")

	out, ok = r.handleApprovalCommand(context.Background(), IncomingMessage{Body: "/deny"})
	assert.True(t, ok)
	assert.Contains(t, out, "usage: /deny")
}

type errSSOStore struct {
	id        sso.Identity
	found     bool
	unbindErr error
}

func (e errSSOStore) Bind(context.Context, string, string, sso.Identity, time.Time) error {
	return nil
}
func (e errSSOStore) Lookup(context.Context, string, string) (sso.Identity, bool, error) {
	return e.id, e.found, nil
}
func (e errSSOStore) Unbind(context.Context, string, string) error { return e.unbindErr }
func (e errSSOStore) Count(context.Context) (int, error)           { return 0, nil }

func TestRouter_CmdLogoutErrorAndUnbound(t *testing.T) {
	r := &Router{
		transport: "slack",
		logger:    slog.Default(),
		ssoStore:  errSSOStore{found: false},
	}
	assert.Equal(t, "not signed in", r.cmdLogout(context.Background(), "u1"))

	r.ssoStore = errSSOStore{
		id:        sso.Identity{Subject: "sub-1"},
		found:     true,
		unbindErr: errors.New("db down"),
	}
	assert.Equal(t, "logout: internal error", r.cmdLogout(context.Background(), "u1"))
}

type failingRouterStore struct {
	*sqlite.Store
	saveErr   error
	deleteErr error
	listErr   error
	loadErr   error
}

func (f *failingRouterStore) Save(ctx context.Context, s *model.Session) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	return f.Store.Save(ctx, s)
}
func (f *failingRouterStore) Delete(ctx context.Context, id string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	return f.Store.Delete(ctx, id)
}
func (f *failingRouterStore) ListBySender(ctx context.Context, sender string, limit int) ([]state.Summary, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.Store.ListBySender(ctx, sender, limit)
}
func (f *failingRouterStore) Load(ctx context.Context, id string) (*model.Session, error) {
	if f.loadErr != nil {
		return nil, f.loadErr
	}
	return f.Store.Load(ctx, id)
}

type failingJIDMap struct {
	*sqlite.JIDMap
	putErr error
}

func (f *failingJIDMap) Put(ctx context.Context, jid, sid string) error {
	if f.putErr != nil {
		return f.putErr
	}
	return f.JIDMap.Put(ctx, jid, sid)
}

func TestRouter_SessionCommandsAndPreviewEdges(t *testing.T) {
	ctx := context.Background()
	st, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "r.db"))
	require.NoError(t, err)
	defer func() { _ = st.Close() }() //nolint:errcheck // test cleanup
	jm, err := sqlite.NewJIDMap(ctx, st)
	require.NoError(t, err)

	fs := &failingRouterStore{Store: st}
	fj := &failingJIDMap{JIDMap: jm}
	r := &Router{
		transport: "telegram",
		store:     fs,
		jidMap:    fj,
		logger:    slog.Default(),
		idleAfter: time.Hour,
		now:       time.Now,
	}

	// Empty-arg usages for /resume, /delete, /find.
	msg, err := r.cmdResume(ctx, "u1", "")
	require.NoError(t, err)
	assert.Contains(t, msg, "usage: /resume")

	msg, err = r.cmdDelete(ctx, "u1", "")
	require.NoError(t, err)
	assert.Contains(t, msg, "usage: /delete")

	msg, err = r.cmdFind(ctx, "u1", "")
	require.NoError(t, err)
	assert.Contains(t, msg, "usage: /find")

	// sessionPreview with missing session, assistant-only, non-text/blank user content.
	assert.Equal(t, "", r.sessionPreview(ctx, "does-not-exist"))
	s1 := agent.NewSession("")
	s1.ID = "aaaa1111-0000-0000-0000-000000000001"
	s1.Sender = r.key("u1")
	s1.Messages = []model.Message{
		model.NewAssistantText("only assistant"),
		{Role: model.RoleUser, Content: []model.Content{
			{Kind: model.ContentImage},
			{Kind: model.ContentText, Text: "   "},
		}},
	}
	require.NoError(t, st.Save(ctx, s1))
	assert.Equal(t, "", r.sessionPreview(ctx, s1.ID))

	// Ambiguous short-id across two sessions sharing prefix "aaaa".
	s2 := agent.NewSession("")
	s2.ID = "aaaa2222-0000-0000-0000-000000000002"
	s2.Sender = r.key("u1")
	require.NoError(t, st.Save(ctx, s2))
	_, err = r.findSessionForSender(ctx, "u1", "aaaa")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ambiguous")

	// /name with empty arg on untitled session.
	require.NoError(t, jm.Put(ctx, r.key("u1"), s1.ID))
	msg, err = r.cmdName(ctx, "u1", "")
	require.NoError(t, err)
	assert.Contains(t, msg, "(untitled)")

	// /resume untitled session with idleAfter > 0 touches UpdatedAt.
	msg, err = r.cmdResume(ctx, "u1", "aaaa2222")
	require.NoError(t, err)
	assert.Contains(t, msg, "(untitled)")

	// /delete untitled non-current session.
	msg, err = r.cmdDelete(ctx, "u1", "aaaa1111")
	require.NoError(t, err)
	assert.Contains(t, msg, "(untitled)")

	// Error branches on store/jidMap.
	fs.saveErr = errors.New("save boom")
	_, err = r.cmdClear(ctx, "u1")
	require.Error(t, err)
	fs.saveErr = nil

	fj.putErr = errors.New("put boom")
	_, err = r.cmdClear(ctx, "u1")
	require.Error(t, err)
	fj.putErr = nil

	fs.listErr = errors.New("list boom")
	_, err = r.findSessionForSender(ctx, "u1", "aaaa")
	require.Error(t, err)
	fs.listErr = nil

	fs.deleteErr = errors.New("del boom")
	s3 := agent.NewSession("third")
	s3.ID = "bbbb3333-0000-0000-0000-000000000003"
	s3.Sender = r.key("u1")
	require.NoError(t, st.Save(ctx, s3))
	_, err = r.cmdDelete(ctx, "u1", "bbbb3333")
	require.Error(t, err)
	fs.deleteErr = nil
}
