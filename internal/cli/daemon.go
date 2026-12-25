package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	a2aclient "github.com/sebastienrousseau/rousseau-agent/internal/a2a/client"
	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/scim"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/sso"
	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/identity"
	"github.com/sebastienrousseau/rousseau-agent/internal/license"
	"github.com/sebastienrousseau/rousseau-agent/internal/llm/claudecli"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability/audit_egress"
	"github.com/sebastienrousseau/rousseau-agent/internal/progress"
	"github.com/sebastienrousseau/rousseau-agent/internal/ratelimit"
	"github.com/sebastienrousseau/rousseau-agent/internal/state"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
	"github.com/sebastienrousseau/rousseau-agent/internal/toolgate"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools/builtin"
	"github.com/sebastienrousseau/rousseau-agent/internal/transport"
)

// daemonWiring bundles the components every long-running-transport
// command (whatsapp, signal, …) shares.
type daemonWiring struct {
	Progress          *progress.Bus
	Provider          agent.Provider
	Agent             *agent.Agent
	Registry          *tools.Registry
	Router            *transport.Router
	CronStore         CronStoreI
	Sessions          state.Store
	Concrete          SearchableStore
	JIDMap            JIDMapI
	ClaudeCache       ClaudeSessionCacheI
	CostStore         SessionCostStoreI
	Identities        identity.Resolver
	routerOpts        transport.RouterOptions
	allowGroups       map[string]bool
	Licence           license.Checker
	SSOBindings       sso.BindingStore
	SCIMServer        *scim.Server
	SCIMAddr          string
	MetricsAddr       string
	OTLPEndpoint      string
	TurnTimeout       time.Duration
	ResumeInterrupted bool
	turnLimiter       *transport.TurnLimiter
	otelShutdown      func(context.Context) error
	TurnJournal       turnJournal
	stopBackground    func()
	toolgate          *toolgate.Server
	A2A               *a2aRuntime
	A2AClients        map[string]*a2aclient.Client
	AuditSink         audit_egress.Sink
	MCPClients        []mcpClientCloser
	RateLimiters      map[string]*ratelimit.KeyedLimiter
	Logger            *slog.Logger
	routers           map[string]*transport.Router
	supervisorMu      sync.Mutex
	supervisors       map[string]*transport.Supervisor
}

// StartBackgroundServers launches any long-running HTTP servers wired
// into daemonWiring (metrics, OTel, SCIM, A2A).
func (w *daemonWiring) StartBackgroundServers(ctx context.Context) {
	if w.MetricsAddr != "" {
		go func() {
			if err := observability.StartMetricsServer(ctx, w.MetricsAddr, w.Logger); err != nil {
				w.Logger.Warn("metrics.serve_failed",
					slog.String("addr", w.MetricsAddr),
					slog.String("err", err.Error()))
			}
		}()
	}
	if w.OTLPEndpoint != "" {
		shutdown, err := observability.StartOTel(ctx, w.OTLPEndpoint, version, w.Logger)
		if err != nil {
			w.Logger.Warn("otel.start_failed",
				slog.String("endpoint", w.OTLPEndpoint),
				slog.String("err", err.Error()))
		} else {
			w.otelShutdown = shutdown
		}
	}
	if w.SCIMServer != nil && w.SCIMAddr != "" {
		go func() {
			if err := w.SCIMServer.ListenAndServe(ctx, w.SCIMAddr); err != nil {
				w.Logger.Warn("scim.serve_failed",
					slog.String("addr", w.SCIMAddr),
					slog.String("err", err.Error()),
				)
			}
		}()
	}
	if w.A2A != nil {
		go runA2AServer(ctx, w.A2A, w.Logger)
	}
}

// Cleanup releases every resource held by the wiring.
func (w *daemonWiring) Cleanup() error {
	if w.stopBackground != nil {
		w.stopBackground()
		w.stopBackground = nil
	}
	if w.toolgate != nil {
		_ = w.toolgate.Close() //nolint:errcheck // best-effort; removes the socket dir
		w.toolgate = nil
	}
	closeMCPClients(w.MCPClients, w.Logger)
	if w.otelShutdown != nil {
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = w.otelShutdown(flushCtx) //nolint:errcheck // best-effort span flush on shutdown
		cancel()
		w.otelShutdown = nil
	}
	if w.AuditSink != nil {
		_ = w.AuditSink.Emit(context.Background(), audit_egress.Record{ //nolint:errcheck // best-effort shutdown breadcrumb
			Category: "daemon", Actor: "rousseau",
			Verb: "stop", Object: "daemon", Result: "success",
		})
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = w.AuditSink.Close(closeCtx) //nolint:errcheck // Close returns ctx err only
		cancel()
	}
	if w.Sessions != nil {
		return w.Sessions.Close()
	}
	return nil
}

// requirePermissionMode refuses to run an unattended claudecli daemon
// whose permission mode was never chosen.
func requirePermissionMode(opts *Options, transportName string) error {
	cfg := opts.Config
	if (cfg.Provider != "" && cfg.Provider != "claudecli") || cfg.ClaudeCLI.PermissionMode != "" {
		return nil
	}
	return fmt.Errorf("%s: claudecli.permission_mode is not set. An unattended daemon cannot answer "+
		"permission prompts, so choose explicitly in config.yaml or via ROUSSEAU_CLAUDECLI_PERMISSION_MODE: "+
		"\"bypassPermissions\" lets claude run any tool for allowlisted senders (the previous implicit default); "+
		"\"dontAsk\" denies anything not pre-approved, e.g. claudecli.extra_args: [\"--allowedTools\", \"Read,Grep,Glob\"]",
		transportName)
}

// requireSenderPolicy refuses to start a chat transport with an empty
// allowlist unless the operator passed --allow-anyone.
func requireSenderPolicy(transportName string, allowlist []string, allowAnyone bool) error {
	if len(allowlist) > 0 || allowAnyone {
		return nil
	}
	return fmt.Errorf("%s: no sender allowlist configured, so anyone who can reach this %s account "+
		"could drive the agent. Set --allow / %s.allowlist, or pass --allow-anyone to accept that explicitly",
		transportName, transportName, transportName)
}

func normalizeEmailAllowlist(in []string) []string {
	out := make([]string, 0, len(in))
	for _, a := range in {
		if a = strings.ToLower(strings.TrimSpace(a)); a != "" {
			out = append(out, a)
		}
	}
	return out
}

// assembleDaemon opens the shared state, wires every agent option, and
// returns the composed pieces ready for a transport to attach a Deliver
// function to the cron scheduler.
func assembleDaemon(ctx context.Context, opts *Options, allowlist []string) (*daemonWiring, error) {
	cfg := opts.Config
	bridge := policyBridgeEnabled(cfg)
	if bridge && cfg.ClaudeCLI.Bare {
		return nil, errors.New("claudecli.bare skips hooks, so rousseau's approver and audit trail " +
			"cannot see claude's tool calls. Turn bare off, or set claudecli.disable_policy_hook: true " +
			"to run ungoverned explicitly")
	}
	provider, err := buildProvider(cfg)
	if err != nil {
		return nil, err
	}
	ds, err := openDaemonStores(ctx, cfg, provider, opts.Logger)
	if err != nil {
		return nil, err
	}
	registry, mcpClients, rateLimiters, err := buildDaemonToolsAndLimits(ctx, opts)
	if err != nil {
		ds.close()
		return nil, err
	}
	gov, err := buildDaemonGovernance(ctx, opts, provider, registry, ds.concrete, ds.reliability)
	if err != nil {
		closeMCPClients(mcpClients, opts.Logger)
		ds.close()
		return nil, err
	}
	progressBus := progress.NewBus(progress.BusOptions{})
	ag := buildDaemonAgent(cfg, provider, registry, ds, gov, progressBus, opts.Logger)
	router, routerOpts := buildDaemonRouter(cfg, provider, ag, ds, gov, allowlist, opts.Logger)
	a2aRt, a2aClients := buildDaemonA2A(cfg.A2A, ag, registry, opts.Logger)

	var gate *toolgate.Server
	if bridge {
		gate, err = startPolicyBridge(ctx, provider, ag, opts.Logger)
		if err != nil {
			closeMCPClients(mcpClients, opts.Logger)
			ds.close()
			return nil, err
		}
	}
	return composeDaemonWiring(cfg, provider, ag, registry, router, routerOpts, ds, gov, progressBus, mcpClients, rateLimiters, a2aRt, a2aClients, gate, opts.Logger), nil
}

func buildDaemonToolsAndLimits(ctx context.Context, opts *Options) (*tools.Registry, []mcpClientCloser, map[string]*ratelimit.KeyedLimiter, error) {
	registry, err := buildDaemonToolRegistry(opts)
	if err != nil {
		return nil, nil, nil, err
	}
	mcpClients, mcpToolNames, err := startMCPClients(ctx, opts.Config.MCP, registry, opts.Logger)
	if err != nil {
		closeMCPClients(mcpClients, opts.Logger)
		return nil, nil, nil, err
	}
	if len(mcpToolNames) > 0 {
		opts.Logger.Info("mcp.clients.ready",
			slog.Int("server_count", len(mcpClients)),
			slog.Int("tool_count", len(mcpToolNames)),
		)
	}
	rateLimiters, err := buildRateLimiters(opts.Config.RateLimit)
	if err != nil {
		closeMCPClients(mcpClients, opts.Logger)
		return nil, nil, nil, err
	}
	return registry, mcpClients, rateLimiters, nil
}

func buildDaemonAgent(cfg *config.Config, provider agent.Provider, registry *tools.Registry, ds *daemonStores, gov *daemonGovernance, progressBus *progress.Bus, logger *slog.Logger) *agent.Agent {
	return agent.New(provider, registry, logger, agent.Options{
		MaxIterations:               cfg.Agent.MaxIterations,
		ToolTimeout:                 cfg.Agent.ToolTimeout,
		MaxToolOutputBytes:          cfg.Agent.MaxToolOutputBytes,
		MaxIdenticalToolCalls:       cfg.Agent.MaxIdenticalToolCalls,
		ParallelTools:               cfg.Agent.ParallelTools,
		DailyBudget:                 agent.NewDailyBudget(cfg.Agent.Budget.PerSenderUSDPerDay),
		SystemPrompt:                systemPrompt(cfg.Agent.SystemPrompt),
		Approver:                    gov.approver,
		Checkpoint:                  func(ctx context.Context, s *agent.Session) error { return ds.sessions.Save(ctx, s) },
		Compressor:                  buildCompressor(cfg.Agent.Compression, provider),
		SkillsProvider:              gov.skillsProv,
		RecallProvider:              buildRecallProvider(ds.concrete),
		CostRecorder:                sqlitestore.NewCostRecorder(ds.costStore, nil),
		Hooks:                       buildHooks(cfg.Hooks, logger),
		Progress:                    progressBus,
		AuditSink:                   gov.auditSink,
		Reliability:                 ds.reliability,
		EnableConfidenceElicitation: cfg.Agent.EnableConfidenceElicitation,
	})
}

func buildDaemonRouter(cfg *config.Config, provider agent.Provider, ag *agent.Agent, ds *daemonStores, gov *daemonGovernance, allowlist []string, logger *slog.Logger) (*transport.Router, transport.RouterOptions) {
	routerOpts := transport.RouterOptions{
		Allowlist:          allowlist,
		SSO:                gov.ssoDir,
		SSOStore:           gov.ssoStore,
		SSOBindingTTL:      cfg.Auth.SSO.BindingTTL,
		AuditSink:          gov.auditSink,
		Approvals:          gov.pendingApprovals,
		BuildStamp:         fmt.Sprintf("%s (commit %s, built %s)", version, commit, buildDate),
		SessionIdleTimeout: cfg.Agent.SessionIdleTimeout,
		LinkCodes:          transport.NewLinkCodes(),
		TurnJournal:        ds.turnJournal,
	}
	if cp, ok := provider.(*claudecli.Provider); ok {
		routerOpts.ForkSession = func(_ context.Context, fromID, toID string) error {
			return cp.ForkSession(fromID, toID)
		}
	}
	return transport.NewRouter(ag, ds.concrete, ds.jidMap, logger, routerOpts), routerOpts
}

func buildDaemonA2A(cfg config.A2AConfig, ag *agent.Agent, registry *tools.Registry, logger *slog.Logger) (*a2aRuntime, map[string]*a2aclient.Client) {
	a2aRt := buildA2AServer(cfg, ag, logger)
	a2aClients := buildA2AClients(cfg.Clients, logger)
	if len(a2aClients) > 0 {
		registry.MustRegister(builtin.NewA2ADispatchTool(a2aClients))
		logger.Info("a2a.dispatch_tool_registered", slog.Int("peer_count", len(a2aClients)))
	}
	return a2aRt, a2aClients
}

func composeDaemonWiring(
	cfg *config.Config,
	provider agent.Provider,
	ag *agent.Agent,
	registry *tools.Registry,
	router *transport.Router,
	routerOpts transport.RouterOptions,
	ds *daemonStores,
	gov *daemonGovernance,
	progressBus *progress.Bus,
	mcpClients []mcpClientCloser,
	rateLimiters map[string]*ratelimit.KeyedLimiter,
	a2aRt *a2aRuntime,
	a2aClients map[string]*a2aclient.Client,
	gate *toolgate.Server,
	logger *slog.Logger,
) *daemonWiring {
	return &daemonWiring{
		TurnJournal:       ds.turnJournal,
		stopBackground:    ds.stopBackground,
		toolgate:          gate,
		Provider:          provider,
		Agent:             ag,
		Registry:          registry,
		Router:            router,
		CronStore:         ds.cronStore,
		Sessions:          ds.sessions,
		Concrete:          ds.concrete,
		JIDMap:            ds.jidMap,
		ClaudeCache:       ds.claudeCache,
		CostStore:         ds.costStore,
		Identities:        ds.identities,
		routerOpts:        routerOpts,
		allowGroups:       allowGroupsByTransport(cfg),
		MCPClients:        mcpClients,
		RateLimiters:      rateLimiters,
		Logger:            logger,
		Progress:          progressBus,
		Licence:           gov.checker,
		SSOBindings:       gov.ssoStore,
		AuditSink:         gov.auditSink,
		SCIMServer:        gov.scimServer,
		SCIMAddr:          gov.scimAddr,
		MetricsAddr:       cfg.Observability.MetricsAddr,
		OTLPEndpoint:      cfg.Observability.OTLPEndpoint,
		TurnTimeout:       cfg.Agent.TurnTimeout,
		ResumeInterrupted: cfg.Agent.ResumeInterrupted,
		turnLimiter:       transport.NewTurnLimiter(cfg.Agent.MaxConcurrentTurns, logger),
		A2A:               a2aRt,
		A2AClients:        a2aClients,
	}
}
