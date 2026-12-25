package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/agent/approval"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/scim"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/sso"
	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/license"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability/audit_egress"
	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
)

// daemonGovernance bundles the licence, approver chain, audit sink,
// skills provider, multi-party manager, SCIM server, and SSO surface.
type daemonGovernance struct {
	checker          license.Checker
	approver         agent.Approver
	pendingApprovals *approval.PendingManager
	skillsProv       agent.SkillsProvider
	auditSink        audit_egress.Sink
	scimServer       *scim.Server
	scimAddr         string
	ssoDir           sso.Directory
	ssoStore         sso.BindingStore
}

// buildDaemonGovernance wires the fail-closed governance chain:
// licence -> approver (outbound -> RBAC -> OPA -> risk -> multi-party ->
// reliability recorder), audit egress, skills, SCIM, and SSO.
func buildDaemonGovernance(
	ctx context.Context,
	opts *Options,
	provider agent.Provider,
	registry *tools.Registry,
	concrete SearchableStore,
	rel reliability.Recorder,
) (*daemonGovernance, error) {
	cfg := opts.Config
	checker := license.Load(license.Source{}, opts.Logger)
	licInfo := checker.Info()
	observability.ObserveLicense(licInfo.Valid, licInfo.ExpiresAt)

	approver, err := buildApproverChain(ctx, cfg, provider, registry, checker, opts.Logger)
	if err != nil {
		return nil, err
	}
	skillsProv, err := buildSkillsProvider(opts, checker)
	if err != nil {
		return nil, err
	}
	auditSink, err := openDaemonAuditSink(ctx, cfg.Observability.AuditEgress, checker, concrete, opts.Logger)
	if err != nil {
		return nil, err
	}
	emitLicenseSnapshot(auditSink, checker)

	var pendingApprovals *approval.PendingManager
	approver, pendingApprovals = wrapWithMultiParty(
		approver, cfg.Agent.Approver.MultiParty, checker,
		newApprovalAuditAdapter(auditSink), opts.Logger,
	)
	approver = &agent.RecordingApprover{
		Inner:      approver,
		Recorder:   rel,
		Severity:   "medium",
		Constraint: "approver-deny",
	}

	scimServer, scimAddr, err := buildSCIM(ctx, cfg.Auth.SSO.SCIM, checker, concrete, opts.Logger)
	if err != nil {
		return nil, err
	}
	ssoDir, ssoStore, err := buildSSO(ctx, cfg.Auth.SSO, checker, concrete, opts.Logger)
	if err != nil {
		return nil, err
	}
	return &daemonGovernance{
		checker:          checker,
		approver:         approver,
		pendingApprovals: pendingApprovals,
		skillsProv:       skillsProv,
		auditSink:        auditSink,
		scimServer:       scimServer,
		scimAddr:         scimAddr,
		ssoDir:           ssoDir,
		ssoStore:         ssoStore,
	}, nil
}

func requireGovernanceProvider(cfg *config.Config, checker license.Checker) error {
	if cfg == nil || checker == nil || !checker.IsEnabled(license.FeatureGovernanceAdvanced) {
		return nil
	}
	if cfg.Provider != "" && cfg.Provider != "claudecli" {
		return nil
	}
	if cfg.ClaudeCLI.AllowLicensedGovernance {
		return nil
	}
	ap := cfg.Agent.Approver
	hasGov := len(ap.RBAC.Rules) > 0 || ap.OPA.PolicyFile != "" || len(ap.MultiParty.Rules) > 0
	if !hasGov {
		return nil
	}
	return errors.New("cli: licensed governance (RBAC, OPA, multi-party) requires an API provider " +
		"(anthropic, openai, bedrock, or vertex) so rousseau's native approver chain governs every tool call; " +
		"set provider to an API backend, or set claudecli.allow_licensed_governance: true to opt in explicitly")
}

func buildApproverChain(ctx context.Context, cfg *config.Config, provider agent.Provider, registry *tools.Registry, checker license.Checker, logger *slog.Logger) (agent.Approver, error) {
	if err := requireGovernanceProvider(cfg, checker); err != nil {
		return nil, err
	}
	approver, err := buildApprover(cfg.Agent.Approver)
	if err != nil {
		return nil, err
	}
	approver = wrapWithOutboundGate(approver, cfg.Agent.Approver, registry)
	approver = wrapWithRBAC(approver, cfg.Agent.Approver.RBAC, checker, logger)
	approver = wrapWithOPA(ctx, approver, cfg.Agent.Approver.OPA, checker, logger)
	approver = wrapWithRisk(approver, cfg.Agent.Approver.Risk, provider, cfg.ClaudeCLI, checker, logger)
	return approver, nil
}

func openDaemonAuditSink(ctx context.Context, cfg config.AuditEgressConfig, checker license.Checker, concrete SearchableStore, logger *slog.Logger) (audit_egress.Sink, error) {
	var chainStore audit_egress.ChainStore
	if cfg.Chained && cfg.Kind != "" {
		cs, err := openAuditChainState(ctx, concrete)
		if err != nil {
			return nil, fmt.Errorf("cli: audit chain state: %w", err)
		}
		chainStore = cs
	}
	return buildAuditSink(cfg, checker, chainStore, logger)
}

// buildSCIM composes the optional SCIM 2.0 SP.
func buildSCIM(ctx context.Context, cfg config.SCIMConfig, checker license.Checker, store SearchableStore, logger *slog.Logger) (*scim.Server, string, error) {
	if cfg.Addr == "" {
		return nil, "", nil
	}
	if checker == nil || !checker.IsEnabled(license.FeatureSSO) {
		logger.Info("scim.licence_required",
			slog.String("addr", cfg.Addr),
			slog.String("feature", string(license.FeatureSSO)),
			slog.String("hint", "add ROUSSEAU_LICENSE_KEY with sso to activate; see docs/COMMERCIAL.md"),
		)
		return nil, "", nil
	}
	if cfg.BearerToken == "" {
		logger.Warn("scim.no_bearer_token",
			slog.String("addr", cfg.Addr),
			slog.String("hint", "SCIM refuses anonymous — set auth.sso.scim.bearer_token from a secret manager"),
		)
		return nil, "", nil
	}
	if err := checkListenTLS(cfg.Addr, cfg.TLSCertFile, cfg.TLSKeyFile, cfg.AllowPlaintext); err != nil {
		logger.Warn("scim.insecure_listen",
			slog.String("addr", cfg.Addr),
			slog.String("err", err.Error()),
		)
		return nil, "", nil
	}
	scimStore, err := openSCIMStore(ctx, store)
	if err != nil {
		return nil, "", fmt.Errorf("cli: scim store: %w", err)
	}
	srv, err := scim.NewServer(scim.ServerConfig{
		Store:       scimStore,
		BearerToken: cfg.BearerToken,
		BaseURL:     cfg.BaseURL,
		Logger:      logger,
		TLSCertFile: cfg.TLSCertFile,
		TLSKeyFile:  cfg.TLSKeyFile,
	})
	if err != nil {
		return nil, "", fmt.Errorf("cli: scim server: %w", err)
	}
	return srv, cfg.Addr, nil
}

// buildAuditSink constructs the enterprise audit-egress sink.
func buildAuditSink(cfg config.AuditEgressConfig, checker license.Checker, chainStore audit_egress.ChainStore, logger *slog.Logger) (audit_egress.Sink, error) {
	inner := audit_egress.New(audit_egress.Config{
		Kind:          audit_egress.Kind(cfg.Kind),
		Endpoint:      cfg.Endpoint,
		Headers:       cfg.Headers,
		BatchSize:     cfg.BatchSize,
		FlushInterval: cfg.FlushInterval,
		QueueSize:     cfg.QueueSize,
		HTTPTimeout:   cfg.HTTPTimeout,
	}, checker, logger)
	if _, isNop := inner.(audit_egress.Nop); isNop {
		return inner, nil
	}
	if otlp, ok := inner.(*audit_egress.OTLPHTTPSink); ok {
		if err := observability.Registry.Register(otlp.Collector()); err != nil {
			logger.Debug("audit_egress.metrics_register", slog.String("err", err.Error()))
		}
	}
	sink := inner
	if cfg.Chained {
		opts := []audit_egress.ChainOption{audit_egress.WithChainLogger(logger)}
		if chainStore != nil {
			opts = append(opts, audit_egress.WithChainStore(chainStore))
		}
		key, err := resolveChainKey(cfg.ChainHMACKeyFile, logger)
		if err != nil {
			return nil, err
		}
		opts = append(opts, audit_egress.WithChainHMACKey(key))
		sink = audit_egress.NewChainedSink(inner, opts...)
	}
	_ = sink.Emit(context.Background(), audit_egress.Record{ //nolint:errcheck // best-effort boot breadcrumb
		Category: "daemon",
		Actor:    "rousseau",
		Verb:     "start",
		Object:   "daemon",
		Result:   "success",
	})
	return sink, nil
}

// emitLicenseSnapshot writes one Category=license record to sink.
func emitLicenseSnapshot(sink audit_egress.Sink, checker license.Checker) {
	if sink == nil || checker == nil {
		return
	}
	info := checker.Info()
	detail := map[string]any{
		"tier":  string(info.Tier),
		"valid": info.Valid,
	}
	if info.Subject != "" {
		detail["subject"] = info.Subject
	}
	if !info.ExpiresAt.IsZero() {
		detail["expires_at"] = info.ExpiresAt.UTC().Format(time.RFC3339)
		detail["expiring"] = info.Expiring
	}
	if info.Reason != "" {
		detail["reason"] = info.Reason
	}
	if len(info.Features) > 0 {
		feats := make([]string, len(info.Features))
		for i, f := range info.Features {
			feats[i] = string(f)
		}
		detail["features"] = feats
	}
	_ = sink.Emit(context.Background(), audit_egress.Record{ //nolint:errcheck // best-effort licence snapshot
		Category: "license",
		Actor:    "rousseau",
		Verb:     "load",
		Object:   string(info.Tier),
		Result:   licenseSnapshotResult(info),
		Detail:   detail,
	})
}

func licenseSnapshotResult(info license.Info) string {
	if !info.Valid {
		if info.Tier == license.TierCore && (info.Reason == "" || info.Reason == "no license configured") {
			return "core"
		}
		return "invalid"
	}
	if info.Expiring {
		return "expiring"
	}
	return "active"
}

// buildSSO composes the [sso.Directory] + [sso.BindingStore] pair.
func buildSSO(ctx context.Context, cfg config.SSOConfig, checker license.Checker, store SearchableStore, logger *slog.Logger) (sso.Directory, sso.BindingStore, error) {
	if cfg.Kind == "" {
		return nil, sso.NoBindings{}, nil
	}
	if err := checkSSOAudience(cfg); err != nil {
		return nil, sso.NoBindings{}, err
	}
	bindings, err := openSSOBindings(ctx, store)
	if err != nil {
		return nil, sso.NoBindings{}, fmt.Errorf("cli: sso bindings: %w", err)
	}
	dir := sso.New(sso.Config{
		Kind: sso.Kind(cfg.Kind),
		OIDC: sso.OIDCConfig{
			Issuer:            cfg.OIDC.Issuer,
			Audience:          cfg.OIDC.Audience,
			AllowAnyAudience:  cfg.OIDC.AllowAnyAudience,
			JWKSAllowedHosts:  cfg.OIDC.JWKSAllowedHosts,
			JWKSRefresh:       cfg.OIDC.JWKSRefresh,
			ClockSkew:         cfg.OIDC.ClockSkew,
			TransportMappings: transportMappingsFromConfig(cfg.OIDC.TransportMappings),
		},
	}, checker, logger)
	if cfg.SCIM.Addr != "" && checker != nil && checker.IsEnabled(license.FeatureSSO) {
		scimStore, err := openSCIMStore(ctx, store)
		if err != nil {
			return nil, bindings, fmt.Errorf("cli: sso scim adapter: %w", err)
		}
		if oidcDir, ok := dir.(*sso.OIDCDirectory); ok {
			oidcDir.WithStore(newSCIMDirectoryStoreFromIface(scimStore, scimGroupNamesFrom(scimStore)))
		}
	}
	return dir, bindings, nil
}

func checkSSOAudience(cfg config.SSOConfig) error {
	if cfg.Kind != string(sso.KindOIDC) || cfg.OIDC.Audience != "" || cfg.OIDC.AllowAnyAudience {
		return nil
	}
	return errors.New("cli: sso.oidc.audience is required: set it to this daemon's client id at the IdP, " +
		"or sso.oidc.allow_any_audience: true for an issuer that serves this daemon alone")
}

func transportMappingsFromConfig(in []config.SSOTransportMapping) []sso.TransportMapping {
	if len(in) == 0 {
		return nil
	}
	out := make([]sso.TransportMapping, len(in))
	for i, m := range in {
		out[i] = sso.TransportMapping{Transport: m.Transport, ClaimKey: m.ClaimKey}
	}
	return out
}

func resolveChainKey(configured string, logger *slog.Logger) ([]byte, error) {
	if configured != "" {
		return readChainKey(configured)
	}
	path, err := defaultChainKeyPath()
	if err != nil {
		return nil, fmt.Errorf("audit chain key: %w", err)
	}
	if key, err := readChainKey(path); err == nil {
		return key, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("audit chain key: generate: %w", err)
	}
	key := []byte(hex.EncodeToString(raw))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("audit chain key: %w", err)
	}
	if err := os.WriteFile(path, key, 0o600); err != nil {
		return nil, fmt.Errorf("audit chain key: %w", err)
	}
	logger.Info("audit_egress.chain_key_generated", slog.String("path", path))
	return key, nil
}

func defaultChainKeyPath() (string, error) {
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "rousseau", "audit-chain.key"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "rousseau", "audit-chain.key"), nil
}

func readChainKey(path string) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("audit chain key: %w", err)
	}
	if perm := fi.Mode().Perm(); perm&0o077 != 0 {
		return nil, fmt.Errorf("audit chain key %s: mode %#o is open to group or others; chmod 0600 it (podman: --secret ...,mode=0400)", path, perm)
	}
	raw, err := os.ReadFile(path) //nolint:gosec // operator-configured path
	if err != nil {
		return nil, fmt.Errorf("audit chain key: %w", err)
	}
	key := bytes.TrimSpace(raw)
	if len(key) < 32 {
		return nil, fmt.Errorf("audit chain key %s: %d bytes, need at least 32", path, len(key))
	}
	return key, nil
}
