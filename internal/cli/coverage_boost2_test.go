// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/a2a"
	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/scim"
	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/license"
	"github.com/sebastienrousseau/rousseau-agent/internal/llm/claudecli"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability/audit_egress"
	"github.com/sebastienrousseau/rousseau-agent/internal/progress"
	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
	"github.com/sebastienrousseau/rousseau-agent/internal/transport"
)

func TestHookCmd_AndOpenPostgresStore(t *testing.T) {
	hook := newHookCmd()
	hook.SetIn(bytes.NewBufferString(`{"tool_name":"bash","tool_input":{}}`))
	hook.SetOut(&bytes.Buffer{})
	hook.SetErr(&bytes.Buffer{})
	hook.SetArgs([]string{"pre-tool-use", "--socket", filepath.Join(t.TempDir(), "missing.sock")})
	require.Error(t, hook.Execute())

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := openPostgresStore(ctx, config.StateConfig{Driver: "postgres"})
	require.Error(t, err)
	_, err = openPostgresStore(ctx, config.StateConfig{
		Driver: "postgres",
		DSN:    "postgres://user:pass@127.0.0.1:1/db?sslmode=disable&connect_timeout=1",
	})
	require.Error(t, err)
}

func TestDaemonWiring_BackgroundServersCleanupAndBridge(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dir := t.TempDir()
	st, err := sqlitestore.Open(ctx, filepath.Join(dir, "d.db"))
	require.NoError(t, err)
	jm, err := sqlitestore.NewJIDMap(ctx, st)
	require.NoError(t, err)

	var bgStopped bool
	sink := &stubAuditSink{}
	w := &daemonWiring{
		Logger:         slog.Default(),
		Sessions:       st,
		Concrete:       st,
		JIDMap:         jm,
		AuditSink:      sink,
		MetricsAddr:    "127.0.0.1:0",
		OTLPEndpoint:   "127.0.0.1:4318",
		routerOpts:     transport.RouterOptions{Allowlist: []string{"allowed-user"}},
		stopBackground: func() { bgStopped = true },
	}
	w.StartBackgroundServers(ctx)

	allowFn := w.SenderAllowed("slack")
	assert.False(t, allowFn("stranger"))
	assert.True(t, allowFn("allowed-user"))

	ag := agent.New(fakeModelProvider{}, tools.NewRegistry(), slog.Default(), agent.Options{})
	_, err = startPolicyBridge(ctx, fakeModelProvider{}, ag, slog.Default())
	require.Error(t, err)

	cp := claudecli.New(claudecli.Config{Binary: "true"})
	gate, err := startPolicyBridge(ctx, cp, ag, slog.Default())
	require.NoError(t, err)
	w.toolgate = gate

	reg := tools.NewRegistry()
	a2aRt, clients := buildDaemonA2A(config.A2AConfig{
		Clients: []config.A2AClientConfig{{Name: "peer1", Endpoint: "http://127.0.0.1:19999"}},
	}, ag, reg, slog.Default())
	assert.Nil(t, a2aRt)
	assert.Len(t, clients, 1)

	cancel()
	require.NoError(t, w.Cleanup())
	assert.True(t, bgStopped)
	assert.Nil(t, w.otelShutdown)
	assert.NotEmpty(t, sink.recs)
}

type fakeModelProvider struct{}

func (fakeModelProvider) Name() string { return "fake" }
func (fakeModelProvider) Complete(context.Context, model.Request) (model.Response, error) {
	return model.Response{Message: model.NewAssistantText("ok"), StopReason: model.StopEndTurn}, nil
}

func TestA2ACommands_FetchKeygenSignAndVerifyEdges(t *testing.T) {
	dir := t.TempDir()
	card := a2a.AgentCard{Name: "peer", URL: "http://127.0.0.1"}
	cardBytes, err := json.Marshal(card)
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/agent-card.json" {
			w.Header().Set("Content-Type", "application/json")
			_, err := w.Write(cardBytes)
			assert.NoError(t, err)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	fetchCmd := newA2AFetchCardCmd()
	var out bytes.Buffer
	fetchCmd.SetOut(&out)
	fetchCmd.SetErr(&bytes.Buffer{})
	fetchCmd.SetArgs([]string{srv.URL})
	require.NoError(t, fetchCmd.Execute())
	assert.Contains(t, out.String(), "peer")

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer errSrv.Close()
	fetchCmd2 := newA2AFetchCardCmd()
	fetchCmd2.SetOut(&bytes.Buffer{})
	fetchCmd2.SetErr(&bytes.Buffer{})
	fetchCmd2.SetArgs([]string{errSrv.URL})
	require.Error(t, fetchCmd2.Execute())

	// Keygen to files and stdout, plus writeKeyOutput error branch.
	privPath := filepath.Join(dir, "k.key")
	pubPath := filepath.Join(dir, "k.pub")
	kgCmd := newA2AKeygenCmd()
	kgCmd.SetOut(&bytes.Buffer{})
	kgCmd.SetErr(&bytes.Buffer{})
	kgCmd.SetArgs([]string{"--priv-out", privPath, "--pub-out", pubPath})
	require.NoError(t, kgCmd.Execute())

	// Sign-card and verify-card via Cobra commands.
	cardPath := filepath.Join(dir, "card.json")
	signedPath := filepath.Join(dir, "signed.json")
	require.NoError(t, os.WriteFile(cardPath, cardBytes, 0o600))

	signCmd := newA2ASignCardCmd()
	signCmd.SetOut(&bytes.Buffer{})
	signCmd.SetErr(&bytes.Buffer{})
	signCmd.SetArgs([]string{"--card", cardPath, "--out", signedPath, "--key", privPath})
	require.NoError(t, signCmd.Execute())

	signCmdMissing := newA2ASignCardCmd()
	signCmdMissing.SetOut(&bytes.Buffer{})
	signCmdMissing.SetErr(&bytes.Buffer{})
	require.Error(t, signCmdMissing.Execute())

	verCmd := newA2AVerifyCardCmd()
	verCmd.SetOut(&bytes.Buffer{})
	verCmd.SetErr(&bytes.Buffer{})
	verCmd.SetArgs([]string{"--card", signedPath, "--trusted-key", pubPath})
	require.NoError(t, verCmd.Execute())

	verCmdMissing := newA2AVerifyCardCmd()
	verCmdMissing.SetOut(&bytes.Buffer{})
	verCmdMissing.SetErr(&bytes.Buffer{})
	require.Error(t, verCmdMissing.Execute())

	// Keygen & sign/verify error branches (after using privPath/pubPath above).
	require.Error(t, a2aKeygenRun(&bytes.Buffer{}, &bytes.Buffer{}, "/dev/null/bad.key", ""))
	require.Error(t, a2aKeygenRun(&bytes.Buffer{}, &bytes.Buffer{}, filepath.Join(dir, "k2.key"), "/dev/null/bad.pub"))
	require.Error(t, writeKeyOutput(errWriter{}, &bytes.Buffer{}, "private", "x", ""))
	require.Error(t, a2aSignCardRun(&bytes.Buffer{}, filepath.Join(dir, "missing.json"), privPath, "-"))
	badCard := filepath.Join(dir, "badcard.json")
	require.NoError(t, os.WriteFile(badCard, []byte("{bad"), 0o600))
	require.Error(t, a2aSignCardRun(&bytes.Buffer{}, badCard, privPath, "-"))
	require.Error(t, a2aSignCardRun(&bytes.Buffer{}, cardPath, filepath.Join(dir, "missing.key"), "-"))
	require.Error(t, a2aSignCardRun(&bytes.Buffer{}, cardPath, privPath, "/dev/null/impossible.json"))
	require.Error(t, a2aVerifyCardRun(&bytes.Buffer{}, &bytes.Buffer{}, filepath.Join(dir, "missing.json"), []string{pubPath}))
	require.Error(t, a2aVerifyCardRun(&bytes.Buffer{}, &bytes.Buffer{}, badCard, []string{pubPath}))
	require.Error(t, a2aVerifyCardRun(&bytes.Buffer{}, &bytes.Buffer{}, cardPath, []string{pubPath}))

	// Audit verify Cobra command error branches.
	audCmd := newAuditVerifyCmd()
	audCmd.SetOut(&bytes.Buffer{})
	audCmd.SetErr(&bytes.Buffer{})
	audCmd.SetArgs([]string{filepath.Join(dir, "missing.json")})
	require.Error(t, audCmd.Execute())

	emptyAudit := filepath.Join(dir, "empty.json")
	require.NoError(t, os.WriteFile(emptyAudit, []byte("{}\n"), 0o600))
	audCmd2 := newAuditVerifyCmd()
	audCmd2.SetOut(&bytes.Buffer{})
	audCmd2.SetErr(&bytes.Buffer{})
	audCmd2.SetArgs([]string{emptyAudit})
	require.Error(t, audCmd2.Execute())

	_, err = loadA2APrivateKey(filepath.Join(dir, "missing.key"))
	require.Error(t, err)
	badKey := filepath.Join(dir, "bad.key")
	require.NoError(t, os.WriteFile(badKey, []byte("not-base64!!!"), 0o600))
	_, err = loadA2APrivateKey(badKey)
	require.Error(t, err)
	_, err = loadA2APublicKeys([]string{filepath.Join(dir, "missing.pub")})
	require.Error(t, err)
}

func TestDoctorSSO_SkillsValidate_Recovery_AndReadiness(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "doc.db")
	st, err := sqlitestore.Open(ctx, dbPath)
	require.NoError(t, err)
	_, err = sqlitestore.NewSSOBindings(ctx, st)
	require.NoError(t, err)
	_, err = sqlitestore.NewSCIMStore(ctx, st)
	require.NoError(t, err)

	// checkSSO: OIDC without issuer + SCIM without bearer token + unlicensed.
	cfg := &config.Config{
		State: config.StateConfig{Driver: "sqlite", Path: dbPath},
		Auth: config.AuthConfig{
			SSO: config.SSOConfig{
				Kind: "oidc",
				SCIM: config.SCIMConfig{Addr: "127.0.0.1:9999"},
			},
		},
	}
	res := checkSSO(ctx, cfg, license.Core())
	assert.NotEmpty(t, res)

	// checkSSO: OIDC with issuer + SCIM with bearer token + licensed stub.
	cfg.Auth.SSO.OIDC.Issuer = "https://idp.example.com"
	cfg.Auth.SSO.SCIM.BearerToken = "tok-secret"
	res2 := checkSSO(ctx, cfg, allowAllLicense{})
	assert.NotEmpty(t, res2)

	// Skills validate Cobra command (human & json + empty dir error).
	skillsDir := filepath.Join(dir, "skills")
	require.NoError(t, os.MkdirAll(filepath.Join(skillsDir, "greet"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(skillsDir, "greet", "SKILL.md"),
		[]byte("---\nname: greet\ndescription: Greet nicely.\n---\nHello!\n"), 0o600))
	vCmd := newSkillsValidateCmd(&Options{Config: cfg, Logger: slog.Default()})
	vCmd.SetOut(&bytes.Buffer{})
	vCmd.SetErr(&bytes.Buffer{})
	vCmd.SetArgs([]string{skillsDir})
	require.NoError(t, vCmd.Execute())

	vCmdJSON := newSkillsValidateCmd(&Options{Config: cfg, Logger: slog.Default()})
	vCmdJSON.SetOut(&bytes.Buffer{})
	vCmdJSON.SetErr(&bytes.Buffer{})
	vCmdJSON.SetArgs([]string{"--json", skillsDir})
	require.NoError(t, vCmdJSON.Execute())
	require.Error(t, runSkillsValidate(&bytes.Buffer{}, &bytes.Buffer{}, "", false))

	// notifyInterruptedTurns with nil journal, error journal, and delivery error.
	notifyInterruptedTurns(ctx, nil, "slack", restartRecovery{}, nil, slog.Default())
	tj, err := sqlitestore.NewTurnJournal(ctx, st)
	require.NoError(t, err)
	require.NoError(t, tj.Begin(ctx, "slack", "u1", "interrupted msg"))
	notifyInterruptedTurns(ctx, tj, "slack", restartRecovery{}, func(context.Context, string, string) error {
		return errors.New("deliver failed")
	}, slog.Default())

	// Closed DB hits openTurnJournal error & TakeInterrupted error.
	require.NoError(t, st.Close())
	_, err = openTurnJournal(ctx, st)
	require.Error(t, err)
	notifyInterruptedTurns(ctx, tj, "slack", restartRecovery{}, nil, slog.Default())

	// startHeartbeat readiness callback exercised via observability.Ready().
	t.Setenv("XDG_DATA_HOME", dir)
	hbCtx, hbCancel := context.WithCancel(ctx)
	startHeartbeat(hbCtx, &Options{Logger: slog.Default()}, "telegram", func() (bool, bool) { return false, true })
	require.Error(t, observability.Ready())

	startHeartbeat(hbCtx, &Options{Logger: slog.Default()}, "telegram", func() (bool, bool) { return true, true })
	require.NoError(t, observability.Ready())

	startHeartbeat(hbCtx, &Options{Logger: slog.Default()}, "slack", nil)
	require.NoError(t, observability.Ready())
	hbCancel()
	time.Sleep(25 * time.Millisecond)

	// Setup defaultConfigPath + writeConfig/writeSetupKeyFiles error paths + eval human output.
	t.Setenv("XDG_CONFIG_HOME", dir)
	cmdDef := newSetupCmd(&Options{Logger: slog.Default()})
	cmdDef.SetOut(&bytes.Buffer{})
	cmdDef.SetArgs([]string{"--yes"})
	require.NoError(t, cmdDef.Execute())

	badW := &setupWizard{out: &bytes.Buffer{}, configPath: "/dev/null/impossible/config.yaml"}
	require.Error(t, badW.writeConfig(setupAnswers{Provider: "anthropic", AnthropicKey: "k"}))
	require.Error(t, writeSetupKeyFiles("/dev/null/impossible", &setupAnswers{AnthropicKey: "k"}))
	require.Error(t, writeSetupKeyFiles("/dev/null/impossible", &setupAnswers{OpenAIKey: "k"}))

	// Eval human output (non-JSON).
	fixturePath := filepath.Join(dir, "f.yaml")
	require.NoError(t, os.WriteFile(fixturePath, []byte("- id: f1\n  prompt: p\n  expect_substring: ok\n"), 0o600))
	eCmd := newEvalCmd(&Options{Logger: slog.Default()})
	eCmd.SetOut(&bytes.Buffer{})
	eCmd.SetArgs([]string{"--fixture", fixturePath, "--dry-run", "--repeats", "1"})
	require.NoError(t, eCmd.Execute())
}

type allowAllLicense struct{}

func (allowAllLicense) IsEnabled(license.Feature) bool { return true }
func (allowAllLicense) Tier() license.Tier             { return license.TierEnterprise }
func (allowAllLicense) Info() license.Info             { return license.Info{Tier: license.TierEnterprise} }

func TestDaemonGovernance_AndFSRootEdges(t *testing.T) {
	dir := t.TempDir()

	badKey := filepath.Join(dir, "open.key")
	require.NoError(t, os.WriteFile(badKey, []byte("01234567890123456789012345678901"), 0o644))
	_, err := readChainKey(badKey)
	require.Error(t, err)

	shortKey := filepath.Join(dir, "short.key")
	require.NoError(t, os.WriteFile(shortKey, []byte("too-short"), 0o600))
	_, err = readChainKey(shortKey)
	require.Error(t, err)

	_, err = openDaemonAuditSink(context.Background(), config.AuditEgressConfig{
		Kind:    "otlp",
		Chained: true,
	}, license.Core(), stubSearchableStore{}, slog.Default())
	require.Error(t, err)

	assert.Equal(t, dir, daemonFSRoot(config.FSConfig{Root: dir}))
	t.Setenv("XDG_DATA_HOME", dir)
	assert.Equal(t, filepath.Join(dir, "rousseau", "workspace"), daemonFSRoot(config.FSConfig{}))
	t.Setenv("XDG_DATA_HOME", "")
	assert.Contains(t, daemonFSRoot(config.FSConfig{}), "workspace")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("ok"))
		assert.NoError(t, err)
	}))
	defer srv.Close()
	pack := buildEvidence(context.Background(), &Options{
		Config: &config.Config{
			State:         config.StateConfig{Driver: "sqlite", Path: filepath.Join(dir, "ev.db")},
			Observability: config.ObservabilityConfig{AuditEgress: config.AuditEgressConfig{Chained: true, ChainHMACKeyFile: badKey}},
		},
		Logger: slog.Default(),
	}, srv.URL, time.Now().UTC())
	assert.NotNil(t, pack.Runtime)

	// buildSCIM: empty, unlicensed, no bearer, insecure non-loopback, unknown store, valid sqlite.
	ctx := context.Background()
	st, err := sqlitestore.Open(ctx, filepath.Join(dir, "scim-cli.db"))
	require.NoError(t, err)
	defer func() { _ = st.Close() }() //nolint:errcheck // test cleanup

	_, _, err = buildSCIM(ctx, config.SCIMConfig{}, allowAllLicense{}, st, slog.Default())
	require.NoError(t, err)
	_, _, err = buildSCIM(ctx, config.SCIMConfig{Addr: "127.0.0.1:0"}, license.Core(), st, slog.Default())
	require.NoError(t, err)
	_, _, err = buildSCIM(ctx, config.SCIMConfig{Addr: "127.0.0.1:0"}, allowAllLicense{}, st, slog.Default())
	require.NoError(t, err)
	_, _, err = buildSCIM(ctx, config.SCIMConfig{Addr: "0.0.0.0:9999", BearerToken: "tok"}, allowAllLicense{}, st, slog.Default())
	require.NoError(t, err)
	_, _, err = buildSCIM(ctx, config.SCIMConfig{Addr: "127.0.0.1:0", BearerToken: "tok"}, allowAllLicense{}, stubSearchableStore{}, slog.Default())
	require.Error(t, err)
	scimSrv, scimAddr, err := buildSCIM(ctx, config.SCIMConfig{Addr: "127.0.0.1:0", BearerToken: "tok"}, allowAllLicense{}, st, slog.Default())
	require.NoError(t, err)
	require.NotNil(t, scimSrv)
	assert.Equal(t, "127.0.0.1:0", scimAddr)

	// StartBackgroundServers with SCIMServer and authenticated A2A runtime.
	authTokFile := filepath.Join(dir, "a2a-tokens.txt")
	require.NoError(t, os.WriteFile(authTokFile, []byte("secret-peer-token\n"), 0o600))
	bgCtx, bgCancel := context.WithCancel(ctx)
	dw := &daemonWiring{
		Logger:     slog.Default(),
		SCIMServer: scimSrv,
		SCIMAddr:   "127.0.0.1:0",
		A2A: buildA2AServer(config.A2AConfig{
			Server: config.A2AServerConfig{
				Enabled:        true,
				Listen:         "127.0.0.1:0",
				AuthTokensFile: authTokFile,
			},
		}, agent.New(fakeModelProvider{}, tools.NewRegistry(), slog.Default(), agent.Options{}), slog.Default()),
	}
	dw.StartBackgroundServers(bgCtx)
	time.Sleep(40 * time.Millisecond)
	bgCancel()

	// Provider builder error branches & skills sign missing-flag error.
	t.Setenv("ANTHROPIC_API_KEY", "")
	_, err = buildAnthropic(&config.Config{})
	require.Error(t, err)
	t.Setenv("OPENAI_API_KEY", "")
	_, err = buildOpenAILike("openai", config.OpenAIConfig{})
	require.Error(t, err)

	signSkillCmd := newSkillsSignCmd()
	signSkillCmd.SetOut(&bytes.Buffer{})
	signSkillCmd.SetErr(&bytes.Buffer{})
	require.Error(t, signSkillCmd.Execute())

	// Audit verify with bad key file.
	audKeyErr := newAuditVerifyCmd()
	audKeyErr.SetOut(&bytes.Buffer{})
	audKeyErr.SetErr(&bytes.Buffer{})
	audKeyErr.SetArgs([]string{"--key-file", badKey, filepath.Join(dir, "missing.json")})
	require.Error(t, audKeyErr.Execute())

	// buildDaemonAgent Checkpoint closure executed on a real turn.
	ds := &daemonStores{concrete: st, sessions: st}
	ds.costStore, err = sqlitestore.NewSessionCostStore(ctx, st)
	require.NoError(t, err)
	gov := &daemonGovernance{approver: agent.AllowAllApprover{}, auditSink: audit_egress.Nop{}}
	dag := buildDaemonAgent(&config.Config{}, fakeModelProvider{}, tools.NewRegistry(), ds, gov, progress.NewBus(progress.BusOptions{}), slog.Default())
	sess := model.NewSession("chk")
	sess.Messages = []model.Message{model.NewUserText("hi")}
	_, err = dag.Turn(ctx, sess)
	require.NoError(t, err)

	// copyFileAtomic error branches (bad dest dir / unwritable dest).
	srcFile := filepath.Join(dir, "src.dat")
	require.NoError(t, os.WriteFile(srcFile, []byte("abc"), 0o600))
	require.Error(t, copyFileAtomic(srcFile, "/dev/null/impossible/dst.dat"))
	require.Error(t, copyFileAtomic(srcFile, filepath.Join(dir, "subdir-as-file", "..")))

	// readLine on empty reader + CR stripping.
	_, err = readLine(bytes.NewReader(nil))
	require.Error(t, err)
	line, err := readLine(bytes.NewBufferString("yes\r\n"))
	require.NoError(t, err)
	assert.Equal(t, "yes", line)

	// config_cmd resolvedConfigPath + skills_wire decodeTrustedPublisherKeys error.
	assert.Equal(t, "/tmp/x.yaml", resolvedConfigPath("/tmp/x.yaml"))
	assert.NotEmpty(t, resolvedConfigPath(""))
	_, err = decodeTrustedPublisherKeys([]string{"not-valid-base64!!!"})
	require.Error(t, err)
	_, err = decodeTrustedPublisherKeys([]string{"AAAA"})
	require.Error(t, err)
}

func TestCLI_FinalCoverageSweep(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	// eval.go: selectEvalRunner --confirm-cost with valid claudecli provider.
	evalRunner, err := selectEvalRunner(&Options{
		Config: &config.Config{Provider: "claudecli", ClaudeCLI: config.ClaudeCLIConfig{Binary: "true"}},
		Logger: slog.Default(),
	}, false, true, &bytes.Buffer{})
	require.NoError(t, err)
	assert.NotNil(t, evalRunner)

	// evidence.go: chainKeyEvidence with empty file (uses default path).
	t.Setenv("XDG_STATE_HOME", dir)
	src, _ := chainKeyEvidence("")
	assert.NotEmpty(t, src)

	// doctor.go: countSCIMDirectory with empty Path.
	_, _, _ = countSCIMDirectory(config.StateConfig{Driver: "sqlite"}) //nolint:errcheck // exercises default path resolution

	// daemon.go: assembleDaemon error paths (bare+bridge, bad rate limit).
	_, err = assembleDaemon(ctx, &Options{
		Config: &config.Config{Provider: "claudecli", ClaudeCLI: config.ClaudeCLIConfig{Bare: true}},
		Logger: slog.Default(),
	}, []string{"u1"})
	require.Error(t, err)

	_, err = assembleDaemon(ctx, &Options{
		Config: &config.Config{
			Provider:  "claudecli",
			ClaudeCLI: config.ClaudeCLIConfig{Binary: "true", DisablePolicyHook: true},
			State:     config.StateConfig{Driver: "sqlite", Path: filepath.Join(dir, "rl.db")},
			RateLimit: config.RateLimitConfig{Default: "not-a-valid-rate"},
		},
		Logger: slog.Default(),
	}, []string{"u1"})
	require.Error(t, err)

	// daemon_governance.go: buildSSO error branches (missing OIDC audience).
	st, err := sqlitestore.Open(ctx, filepath.Join(dir, "sso2.db"))
	require.NoError(t, err)
	defer func() { _ = st.Close() }() //nolint:errcheck // test cleanup
	_, _, err = buildSSO(ctx, config.SSOConfig{
		Kind: "oidc",
		OIDC: config.SSOOIDCConfig{Issuer: "https://idp.example.com"},
	}, allowAllLicense{}, st, slog.Default())
	require.Error(t, err)

	// sso_scim_adapter.go: primaryEmail fallback when no email has Primary=true.
	assert.Equal(t, "a@example.com", primaryEmail(scim.User{Emails: []scim.Email{{Value: "a@example.com"}}}))

	// skills_validate.go + reliability.go: JSON write error branches.
	require.Error(t, emitJSON(errWriter{}, []validationRecord{{Path: "x", OK: true}}, 0))
	require.Error(t, renderReliabilityJSON(errWriter{}, reliability.Summary{}, nil))

	// migrate.go: statePath with explicit path and default.
	p1, err := statePath("/a/b.db")
	require.NoError(t, err)
	assert.Equal(t, "/a/b.db", p1)
	p2, err := statePath("")
	require.NoError(t, err)
	assert.NotEmpty(t, p2)

	// mcp_clients.go: closeMCPClients with closer returning error.
	closeMCPClients([]mcpClientCloser{errCloser{}}, slog.Default())

	// Transport commands flag/policy rejection branches (no network, immediate return).
	baseOpts := &Options{
		Config: &config.Config{Provider: "claudecli", ClaudeCLI: config.ClaudeCLIConfig{PermissionMode: "dontAsk"}},
		Logger: slog.Default(),
	}
	for _, cmd := range []*cobra.Command{
		newWhatsAppCmd(baseOpts),
		newTelegramCmd(baseOpts),
		newSlackCmd(baseOpts),
		newDiscordCmd(baseOpts),
		newSignalCmd(baseOpts),
		newSMSCmd(baseOpts),
		newMatrixCmd(baseOpts),
		newEmailCmd(baseOpts),
		newIMessageCmd(baseOpts),
	} {
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{})
		require.Error(t, cmd.Execute())
	}

	// buildA2AClients with missing trusted key file.
	_ = buildA2AClients([]config.A2AClientConfig{{
		Name:                 "p1",
		Endpoint:             "http://127.0.0.1:9999",
		TrustedPublisherKeys: []string{filepath.Join(dir, "nope.pub")},
	}}, slog.Default())

	// doctor_dsn.go, listen_guard.go, init.go, root.go helper edge cases.
	assert.True(t, looksLikePostgresDSN("postgresql://host/db"))
	assert.True(t, looksLikePostgresDSN("postgres://host/db"))
	assert.False(t, looksLikePostgresDSN("/var/lib/state.db"))
	assert.True(t, isLoopbackListen("localhost:8080"))
	assert.True(t, isLoopbackListen("[::1]:8080"))
	assert.False(t, isLoopbackListen("bad-host-port"))
	fakeClaude := filepath.Join(dir, "claude")
	require.NoError(t, os.WriteFile(fakeClaude, []byte("#!/bin/sh\n"), 0o700))
	t.Setenv("PATH", dir)
	assert.Equal(t, fakeClaude, claudeBinary())
	t.Setenv("PATH", "")
	assert.Equal(t, "claude", claudeBinary())
	assert.Nil(t, needsOperator(nil))

	// session.go: newSessionDeleteBySenderCmd error branches + resolveSenderKey.
	delCmd := newSessionDeleteBySenderCmd(&Options{
		Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: filepath.Join(dir, "sso2.db")}},
		Logger: slog.Default(),
	})
	delCmd.SetOut(&bytes.Buffer{})
	delCmd.SetErr(&bytes.Buffer{})
	delCmd.SetArgs([]string{"--sender", "telegram:nobody", "--yes"})
	_ = delCmd.Execute() //nolint:errcheck // error depends on sender presence

	// whatsapp.go / telegram.go / slack.go / discord.go / signal.go / sms.go / matrix.go / email.go / imessage.go:
	// pass --allow-anyone with broken provider so command runs past requireSenderPolicy into assembleDaemon error.
	badProvOpts := &Options{
		Config: &config.Config{Provider: "unknown-provider"},
		Logger: slog.Default(),
	}
	for _, cmd := range []*cobra.Command{
		newWhatsAppCmd(badProvOpts),
		newTelegramCmd(badProvOpts),
		newSlackCmd(badProvOpts),
		newDiscordCmd(badProvOpts),
		newSignalCmd(badProvOpts),
		newSMSCmd(badProvOpts),
		newMatrixCmd(badProvOpts),
		newEmailCmd(badProvOpts),
		newIMessageCmd(badProvOpts),
	} {
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{"--allow-anyone"})
		require.Error(t, cmd.Execute())
	}

	// audit.go: newAuditCmd wrapper.
	assert.NotNil(t, newAuditCmd())

	// skills.go: newSkillsSignCmd to stdout, to file, and write error.
	privPath := filepath.Join(dir, "skill.key")
	require.NoError(t, a2aKeygenRun(&bytes.Buffer{}, &bytes.Buffer{}, privPath, filepath.Join(dir, "skill.pub")))
	manPath := filepath.Join(dir, "manifest.json")
	require.NoError(t, os.WriteFile(manPath, []byte(`{"name":"demo","version":"1.0.0","publisher":"pub","published_at":"2026-08-15T00:00:00Z"}`), 0o600))
	contentPath := filepath.Join(dir, "skill.md")
	require.NoError(t, os.WriteFile(contentPath, []byte("# Demo skill\n"), 0o600))

	signOut := filepath.Join(dir, "demo.skill.json")
	sCmd1 := newSkillsSignCmd()
	sCmd1.SetOut(&bytes.Buffer{})
	sCmd1.SetErr(&bytes.Buffer{})
	sCmd1.SetArgs([]string{"--manifest", manPath, "--content-file", contentPath, "--key", privPath, "--out", signOut})
	require.NoError(t, sCmd1.Execute())

	sCmd2 := newSkillsSignCmd()
	sCmd2.SetOut(&bytes.Buffer{})
	sCmd2.SetErr(&bytes.Buffer{})
	sCmd2.SetArgs([]string{"--manifest", manPath, "--content-file", contentPath, "--key", privPath, "--out", "-"})
	require.NoError(t, sCmd2.Execute())

	sCmdErr := newSkillsSignCmd()
	sCmdErr.SetOut(&bytes.Buffer{})
	sCmdErr.SetErr(&bytes.Buffer{})
	sCmdErr.SetArgs([]string{"--manifest", manPath, "--content-file", contentPath, "--key", privPath, "--out", "/dev/null/bad.skill.json"})
	require.Error(t, sCmdErr.Execute())

	// migrate.go: newMigrateCmd with missing DB (--down and default).
	mCmd := newMigrateCmd(&Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: filepath.Join(dir, "no-such.db")}}, Logger: slog.Default()})
	mCmd.SetOut(&bytes.Buffer{})
	mCmd.SetErr(&bytes.Buffer{})
	mCmd.SetArgs([]string{"--down"})
	require.Error(t, mCmd.Execute())

	// chat.go & session.go: newChatCmd with bad provider + newSessionListCmd.
	cCmd := newChatCmd(badProvOpts)
	cCmd.SetOut(&bytes.Buffer{})
	cCmd.SetErr(&bytes.Buffer{})
	require.Error(t, cCmd.Execute())

	slCmd := newSessionListCmd(&Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: filepath.Join(dir, "sso2.db")}}, Logger: slog.Default()})
	slCmd.SetOut(&bytes.Buffer{})
	slCmd.SetErr(&bytes.Buffer{})
	slCmd.SetArgs([]string{})
	require.NoError(t, slCmd.Execute())

	// a2a_handler.go: OnTask error branch and happy path.
	h := newA2ATaskHandler(agent.New(errModelProvider{}, tools.NewRegistry(), slog.Default(), agent.Options{}), nil, slog.Default())
	var gotUpdates []a2a.TaskUpdate
	require.NoError(t, h.OnTask(ctx, a2a.Task{TaskID: "t1", Prompt: "hello"}, func(u a2a.TaskUpdate) {
		gotUpdates = append(gotUpdates, u)
	}))
	assert.NotEmpty(t, gotUpdates)

	hOK := newA2ATaskHandler(agent.New(fakeModelProvider{}, tools.NewRegistry(), slog.Default(), agent.Options{}), nil, slog.Default())
	gotUpdates = nil
	require.NoError(t, hOK.OnTask(ctx, a2a.Task{TaskID: "t2", Prompt: "hello"}, func(u a2a.TaskUpdate) {
		gotUpdates = append(gotUpdates, u)
	}))
	assert.NotEmpty(t, gotUpdates)

	// migrate.go: postgres up/down and unknown driver error branches.
	for _, tc := range []struct {
		drv  string
		args []string
	}{
		{"postgres", []string{}},
		{"postgres", []string{"--down"}},
		{"bogus", []string{}},
	} {
		mc := newMigrateCmd(&Options{Config: &config.Config{State: config.StateConfig{Driver: tc.drv}}, Logger: slog.Default()})
		mc.SetOut(&bytes.Buffer{})
		mc.SetErr(&bytes.Buffer{})
		mc.SetArgs(tc.args)
		require.Error(t, mc.Execute())
	}

	// requirePermissionMode rejection branch across every transport command.
	noPermOpts := &Options{Config: &config.Config{Provider: "claudecli"}, Logger: slog.Default()}
	for _, cmd := range []*cobra.Command{
		newWhatsAppCmd(noPermOpts),
		newTelegramCmd(noPermOpts),
		newSlackCmd(noPermOpts),
		newDiscordCmd(noPermOpts),
		newSignalCmd(noPermOpts),
		newSMSCmd(noPermOpts),
		newMatrixCmd(noPermOpts),
		newEmailCmd(noPermOpts),
		newIMessageCmd(noPermOpts),
	} {
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{})
		require.Error(t, cmd.Execute())
	}

	// assembleBundle error branches (missing manifest, bad JSON, missing content, bad SBOM, bad key).
	_, err = assembleBundle(filepath.Join(dir, "nope.json"), contentPath, "", privPath)
	require.Error(t, err)
	badJSON := filepath.Join(dir, "bad.json")
	require.NoError(t, os.WriteFile(badJSON, []byte("{bad"), 0o600))
	_, err = assembleBundle(badJSON, contentPath, "", privPath)
	require.Error(t, err)
	_, err = assembleBundle(manPath, filepath.Join(dir, "nope.md"), "", privPath)
	require.Error(t, err)
	_, err = assembleBundle(manPath, contentPath, filepath.Join(dir, "nope.sbom"), privPath)
	require.Error(t, err)
	_, err = assembleBundle(manPath, contentPath, badJSON, privPath)
	require.Error(t, err)
	_, err = assembleBundle(manPath, contentPath, "", filepath.Join(dir, "nope.key"))
	require.Error(t, err)

	// buildFSGuard with ChainHMACKeyFile set.
	fsg, err := buildFSGuard(config.FSConfig{Root: dir}, config.AuditEgressConfig{ChainHMACKeyFile: filepath.Join(dir, "k.key")})
	require.NoError(t, err)
	assert.NotNil(t, fsg)

	// a2a_daemon.go: invalid TrustedProxies & missing SigningKeyFile branches.
	tokF := filepath.Join(dir, "a2a-t2.txt")
	require.NoError(t, os.WriteFile(tokF, []byte("tok\n"), 0o600))
	assert.Nil(t, buildA2AServer(config.A2AConfig{
		Server: config.A2AServerConfig{
			Enabled:        true,
			Listen:         "127.0.0.1:0",
			AuthTokensFile: tokF,
			TrustedProxies: []string{"not-an-ip-or-cidr"},
		},
	}, agent.New(fakeModelProvider{}, tools.NewRegistry(), slog.Default(), agent.Options{}), slog.Default()))

	rtUnsigned := buildA2AServer(config.A2AConfig{
		Server: config.A2AServerConfig{
			Enabled:        true,
			Listen:         "127.0.0.1:0",
			AuthTokensFile: tokF,
			PublicURL:      "https://agent.example.com",
			SigningKeyFile: filepath.Join(dir, "missing.key"),
		},
	}, agent.New(fakeModelProvider{}, tools.NewRegistry(), slog.Default(), agent.Options{}), slog.Default())
	require.NotNil(t, rtUnsigned)
	assert.False(t, rtUnsigned.Signed)

	// Transport env allowlist parsing paths (all hit bad provider right after).
	t.Setenv("ROUSSEAU_WHATSAPP_ALLOW", "15551234567@s.whatsapp.net")
	t.Setenv("ROUSSEAU_TELEGRAM_ALLOW", "12345")
	t.Setenv("ROUSSEAU_SLACK_ALLOW", "U12345")
	t.Setenv("ROUSSEAU_DISCORD_ALLOW", "99999")
	for _, cmd := range []*cobra.Command{
		newWhatsAppCmd(badProvOpts),
		newTelegramCmd(badProvOpts),
		newSlackCmd(badProvOpts),
		newDiscordCmd(badProvOpts),
	} {
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{})
		require.Error(t, cmd.Execute())
	}

	// checkEmailSenders with empty allowlist & populated allowlist.
	_ = checkEmailSenders(config.EmailConfig{}, nil, badProvOpts)                 //nolint:errcheck // exercises empty allowlist
	_ = checkEmailSenders(config.EmailConfig{}, []string{"a@b.com"}, badProvOpts) //nolint:errcheck // exercises populated allowlist
}

type errModelProvider struct{}

func (errModelProvider) Name() string { return "err" }
func (errModelProvider) Complete(context.Context, model.Request) (model.Response, error) {
	return model.Response{}, errors.New("provider boom")
}

type errCloser struct{}

func (errCloser) Name() string { return "err-mcp" }
func (errCloser) Close() error { return errors.New("close err") }

var _ audit_egress.Sink = (*stubAuditSink)(nil)
