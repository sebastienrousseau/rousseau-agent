// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent/approval"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/scim"
	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability/audit_egress"
	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
	"github.com/sebastienrousseau/rousseau-agent/internal/state"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

type stubAuditSink struct{ recs []audit_egress.Record }

func (s *stubAuditSink) Emit(_ context.Context, r audit_egress.Record) error {
	s.recs = append(s.recs, r)
	return nil
}
func (s *stubAuditSink) Close(context.Context) error { return nil }
func (s *stubAuditSink) Stats() audit_egress.Stats   { return audit_egress.Stats{} }

func TestApprovalAuditAdapter_AllPaths(t *testing.T) {
	ctx := context.Background()
	var nilAdapter *approvalAuditAdapter
	nilAdapter.EmitApprovalRequest(ctx, approval.PendingRecord{})
	nilAdapter.EmitApprovalVote(ctx, "t", "u", approval.VerdictApprove, true)
	nilAdapter.EmitApprovalResolved(ctx, approval.PendingRecord{}, approval.VerdictApprove)

	sink := &stubAuditSink{}
	a := newApprovalAuditAdapter(sink)
	rec := approval.PendingRecord{
		Token:       "tok-1",
		Tool:        "bash",
		Requester:   "alice",
		NeededCount: 2,
		ExpiresAt:   time.Now().UTC().Add(time.Minute),
		SessionID:   "s1",
		InputSHA256: "abcdef0123456789",
		Votes:       map[string]approval.Verdict{"bob": approval.VerdictApprove},
	}
	a.EmitApprovalRequest(ctx, rec)
	a.EmitApprovalVote(ctx, "tok-1", "bob", approval.VerdictApprove, true)
	a.EmitApprovalVote(ctx, "tok-1", "alice", approval.VerdictApprove, false)
	a.EmitApprovalResolved(ctx, rec, approval.VerdictApprove)

	require.Len(t, sink.recs, 4)
	assert.Equal(t, "counted", sink.recs[1].Result)
	assert.Equal(t, "not_counted", sink.recs[2].Result)
	assert.Equal(t, "resolve", sink.recs[3].Verb)
}

func TestSetupWizard_InteractiveProvidersAndTransports(t *testing.T) {
	dir := t.TempDir()

	// 1. Anthropic with key + WhatsApp with JID.
	var out bytes.Buffer
	w := &setupWizard{
		in:         strings.NewReader("2\nsk-ant-secret\n1\n15551234567@s.whatsapp.net\n"),
		out:        &out,
		configPath: filepath.Join(dir, "ant", "config.yaml"),
	}
	ans, err := w.askAll(bufio.NewScanner(w.in))
	require.NoError(t, err)
	assert.Equal(t, "anthropic", ans.Provider)
	assert.Equal(t, "sk-ant-secret", ans.AnthropicKey)
	assert.Equal(t, "whatsapp", ans.Transport)
	assert.Equal(t, "15551234567@s.whatsapp.net", ans.WhatsAppJID)
	require.NoError(t, w.writeConfig(ans))
	w.printNextSteps(ans)
	assert.Contains(t, out.String(), "ROUSSEAU_WHATSAPP_ALLOW=15551234567@s.whatsapp.net")

	// 2. OpenAI with key + CLI transport.
	out.Reset()
	w2 := &setupWizard{
		in:         strings.NewReader("openai\nsk-oai-secret\ncli\n"),
		out:        &out,
		configPath: filepath.Join(dir, "oai", "config.yaml"),
	}
	ans2, err := w2.askAll(bufio.NewScanner(w2.in))
	require.NoError(t, err)
	assert.Equal(t, "openai", ans2.Provider)
	assert.Equal(t, "cli", ans2.Transport)
	require.NoError(t, w2.writeConfig(ans2))
	w2.printNextSteps(ans2)
	assert.Contains(t, out.String(), "rousseau chat")

	// 3. Ollama with custom URL + Telegram transport.
	out.Reset()
	w3 := &setupWizard{
		in:         strings.NewReader("ollama\nhttp://127.0.0.1:11434/v1\ntelegram\n"),
		out:        &out,
		configPath: filepath.Join(dir, "oll", "config.yaml"),
	}
	ans3, err := w3.askAll(bufio.NewScanner(w3.in))
	require.NoError(t, err)
	assert.Equal(t, "ollama", ans3.Provider)
	assert.Equal(t, "http://127.0.0.1:11434/v1", ans3.OllamaURL)
	assert.Equal(t, "telegram", ans3.Transport)
	require.NoError(t, w3.writeConfig(ans3))
	w3.printNextSteps(ans3)
	assert.Contains(t, out.String(), "rousseau telegram")

	// 4. askChoice / askString fallbacks: unknown choice, empty default, EOF.
	w4 := &setupWizard{out: &bytes.Buffer{}}
	got, err := w4.askChoice(bufio.NewScanner(strings.NewReader("bogus\n")), "q?", []string{"a — first", "b — second"}, "a")
	require.NoError(t, err)
	assert.Equal(t, "a", got)
	got, err = w4.askChoice(bufio.NewScanner(strings.NewReader("\n")), "q?", []string{"a — first"}, "a")
	require.NoError(t, err)
	assert.Equal(t, "a", got)
	got, err = w4.askChoice(bufio.NewScanner(strings.NewReader("")), "q?", []string{"a — first"}, "a")
	require.NoError(t, err)
	assert.Equal(t, "a", got)
	str, err := w4.askString(bufio.NewScanner(strings.NewReader("\n")), "url?", "http://default")
	require.NoError(t, err)
	assert.Equal(t, "http://default", str)
	str, err = w4.askString(bufio.NewScanner(strings.NewReader("")), "url?", "http://eof")
	require.NoError(t, err)
	assert.Equal(t, "http://eof", str)

	// 5. Cobra command execution in non-interactive mode.
	cmd := newSetupCmd(&Options{Logger: slog.Default()})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--non-interactive", "--provider", "anthropic", "--transport", "cli", "--config", filepath.Join(dir, "cmd.yaml")})
	require.NoError(t, cmd.Execute())
}

func TestEvalCmd_AndRecorderPaths(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "eval.db")
	fixturePath := filepath.Join(dir, "fixtures.yaml")
	require.NoError(t, os.WriteFile(fixturePath, []byte("- id: f1\n  prompt: say ok\n  expect_substring: ok\n"), 0o600))

	cfg := &config.Config{State: config.StateConfig{Driver: "sqlite", Path: dbPath, DSN: dbPath}}
	opts := &Options{Config: cfg, Logger: slog.Default()}

	// Missing --fixture fails.
	cmd := newEvalCmd(opts)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--dry-run"})
	require.Error(t, cmd.Execute())

	// Valid --dry-run persists into SQLite via openEvalRecorder.
	var out bytes.Buffer
	cmd2 := newEvalCmd(opts)
	cmd2.SetOut(&out)
	cmd2.SetErr(&bytes.Buffer{})
	cmd2.SetArgs([]string{"--fixture", fixturePath, "--dry-run", "--repeats", "1", "--json"})
	require.NoError(t, cmd2.Execute())
	assert.Contains(t, out.String(), "f1")

	// selectEvalRunner error branches.
	_, err := selectEvalRunner(opts, true, true, &bytes.Buffer{})
	require.Error(t, err)
	_, err = selectEvalRunner(opts, false, false, &bytes.Buffer{})
	require.Error(t, err)
	_, err = selectEvalRunner(nil, false, true, &bytes.Buffer{})
	require.Error(t, err)
	_, err = selectEvalRunner(&Options{Config: &config.Config{Provider: "unknown-prov"}}, false, true, &bytes.Buffer{})
	require.Error(t, err)

	// openEvalRecorder fallbacks (nil opts, invalid DSN).
	rec, closer := openEvalRecorder(nil)
	assert.NotNil(t, rec)
	assert.Nil(t, closer)
	rec2, closer2 := openEvalRecorder(&Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: "/dev/null/bad.db", DSN: "/dev/null/bad.db"}}})
	assert.NotNil(t, rec2)
	assert.Nil(t, closer2)
}

type stubSearchableStore struct{}

func (stubSearchableStore) Load(context.Context, string) (*model.Session, error) { return nil, nil }
func (stubSearchableStore) Save(context.Context, *model.Session) error           { return nil }
func (stubSearchableStore) List(context.Context, int) ([]state.Summary, error)   { return nil, nil }
func (stubSearchableStore) Delete(context.Context, string) error                 { return nil }
func (stubSearchableStore) Close() error                                         { return nil }
func (stubSearchableStore) EnsureSearch(context.Context) error                   { return nil }
func (stubSearchableStore) ListBySender(context.Context, string, int) ([]state.Summary, error) {
	return nil, nil
}
func (stubSearchableStore) Search(context.Context, string, sqlitestore.SearchOptions) ([]sqlitestore.SearchHit, error) {
	return nil, nil
}
func (stubSearchableStore) SearchScoped(context.Context, string, string, sqlitestore.SearchOptions) ([]sqlitestore.SearchHit, error) {
	return nil, nil
}
func (stubSearchableStore) SearchBySender(context.Context, string, string, sqlitestore.SearchOptions) ([]sqlitestore.SearchHit, error) {
	return nil, nil
}
func (stubSearchableStore) RecentSessions(context.Context, int) ([]*model.Session, error) {
	return nil, nil
}

func TestExtensionStores_UnknownStoreType(t *testing.T) {
	ctx := context.Background()
	var s SearchableStore = stubSearchableStore{}

	_, err := openCronStore(ctx, s)
	require.Error(t, err)
	_, err = openSessionCostStore(ctx, s)
	require.Error(t, err)
	_, err = openIdentityStore(ctx, s)
	require.Error(t, err)
	_, err = openJIDMap(ctx, s)
	require.Error(t, err)
	_, err = openClaudeSessionCache(ctx, s)
	require.Error(t, err)
	_, err = openReliabilitySampleStore(ctx, s, slog.Default())
	require.Error(t, err)
	_, err = openTurnJournal(ctx, s)
	require.Error(t, err)
	_, err = openAuditChainState(ctx, s)
	require.Error(t, err)
	_, err = openSCIMStore(ctx, s)
	require.Error(t, err)
	_, err = openSSOBindings(ctx, s)
	require.Error(t, err)
	assert.Nil(t, scimGroupNamesFrom(nil))
}

func TestBackupRestoreAndHealthPaths(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	st, err := sqlitestore.Open(ctx, dbPath)
	require.NoError(t, err)
	require.NoError(t, st.Close())

	opts := &Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: dbPath}}, Logger: slog.Default()}

	// Backup via Cobra command (default timestamped output + explicit --out).
	bakCmd := newBackupCmd(opts)
	var out bytes.Buffer
	bakCmd.SetOut(&out)
	bakCmd.SetArgs([]string{})
	require.NoError(t, bakCmd.Execute())
	assert.Contains(t, out.String(), "backup written to")

	bakFile := filepath.Join(dir, "explicit.bak")
	require.NoError(t, runBackup(ctx, &bytes.Buffer{}, opts, bakFile))

	// Restore via Cobra command (fails without --force, succeeds with --force).
	rstCmd := newRestoreCmd(opts)
	rstCmd.SetOut(&bytes.Buffer{})
	rstCmd.SetErr(&bytes.Buffer{})
	rstCmd.SetArgs([]string{bakFile})
	require.Error(t, rstCmd.Execute())

	rstCmd2 := newRestoreCmd(opts)
	rstCmd2.SetOut(&bytes.Buffer{})
	rstCmd2.SetArgs([]string{"--force", bakFile})
	require.NoError(t, rstCmd2.Execute())

	// Error paths for runBackup / runRestore / copyFileAtomic.
	require.Error(t, runBackup(ctx, &bytes.Buffer{}, nil, ""))
	require.Error(t, runBackup(ctx, &bytes.Buffer{}, &Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: ":memory:"}}}, ""))
	require.Error(t, runRestore(&bytes.Buffer{}, nil, bakFile, true))
	require.Error(t, runRestore(&bytes.Buffer{}, &Options{Config: &config.Config{State: config.StateConfig{Driver: "postgres"}}}, bakFile, true))
	require.Error(t, runRestore(&bytes.Buffer{}, &Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: ":memory:"}}}, bakFile, true))
	require.Error(t, copyFileAtomic(filepath.Join(dir, "missing.bak"), dbPath))
	require.Error(t, sqliteVacuumBackup(ctx, dbPath, "/dev/null/impossible/out.bak"))

	// Health: rousseauDataDir (with and without XDG_DATA_HOME) + startHeartbeat.
	t.Setenv("XDG_DATA_HOME", dir)
	dd, err := rousseauDataDir()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "rousseau"), dd)

	t.Setenv("XDG_DATA_HOME", "")
	dd2, err := rousseauDataDir()
	require.NoError(t, err)
	assert.Contains(t, dd2, "rousseau")

	t.Setenv("XDG_DATA_HOME", dir)
	hbCtx, hbCancel := context.WithCancel(ctx)
	startHeartbeat(hbCtx, opts, "telegram", func() (bool, bool) { return false, true })
	startHeartbeat(hbCtx, opts, "slack", nil)
	hbCancel()
	time.Sleep(25 * time.Millisecond)
}

func TestReliabilityDoctorGovernanceAndRetentionPaths(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "app.db")
	st, err := sqlitestore.Open(ctx, dbPath)
	require.NoError(t, err)

	// Seed reliability sample and verify loadPersistedReliabilitySamples.
	relStore, err := sqlitestore.NewReliabilitySampleStore(ctx, st, slog.Default())
	require.NoError(t, err)
	relStore.Record(reliability.Sample{
		At:        time.Now().UTC(),
		Dimension: reliability.DimSafety,
		SubMetric: "turn",
		Value:     1,
	})

	// Seed SCIM user & group and verify countSCIMDirectory.
	scimStore, err := sqlitestore.NewSCIMStore(ctx, st)
	require.NoError(t, err)
	_, err = scimStore.CreateUser(ctx, scim.User{ID: "u1", UserName: "alice"})
	require.NoError(t, err)
	_, err = scimStore.CreateGroup(ctx, scim.Group{ID: "g1", DisplayName: "sre"})
	require.NoError(t, err)

	agg := reliability.NewAggregator(0)
	loadPersistedReliabilitySamples(nil, agg, time.Hour)
	loadPersistedReliabilitySamples(&Options{
		Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: dbPath, DSN: dbPath}},
		Logger: slog.Default(),
	}, agg, time.Hour)

	u, g, err := countSCIMDirectory(config.StateConfig{Driver: "sqlite", Path: dbPath})
	require.NoError(t, err)
	assert.Equal(t, 1, u)
	assert.Equal(t, 1, g)
	_, _, err = countSCIMDirectory(config.StateConfig{Driver: "postgres"})
	require.Error(t, err)

	// transportMappingsFromConfig + resolveChainKey + defaultChainKeyPath.
	assert.Nil(t, transportMappingsFromConfig(nil))
	mapped := transportMappingsFromConfig([]config.SSOTransportMapping{{Transport: "slack", ClaimKey: "sub"}})
	require.Len(t, mapped, 1)
	assert.Equal(t, "slack", mapped[0].Transport)

	t.Setenv("XDG_STATE_HOME", dir)
	key1, err := resolveChainKey("", slog.Default())
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(key1), 32)
	key2, err := resolveChainKey("", slog.Default())
	require.NoError(t, err)
	assert.Equal(t, key1, key2)

	t.Setenv("XDG_STATE_HOME", "")
	p, err := defaultChainKeyPath()
	require.NoError(t, err)
	assert.Contains(t, p, "audit-chain.key")

	// startSessionRetentionLoop: unsupported store + supported sqlite store.
	var wg sync.WaitGroup
	rCtx, rCancel := context.WithCancel(ctx)
	startSessionRetentionLoop(rCtx, &wg, config.StateConfig{SessionTTL: time.Hour}, stubSearchableStore{}, slog.Default())
	startSessionRetentionLoop(rCtx, &wg, config.StateConfig{SessionTTL: time.Hour}, st, slog.Default())
	rCancel()
	wg.Wait()
	require.NoError(t, st.Close())

	// writeHealthJSON error writer branch.
	err = writeHealthJSON(errWriter{}, "slack", errors.New("dead"))
	require.Error(t, err)
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
