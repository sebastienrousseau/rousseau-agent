package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/control"
	rcron "github.com/sebastienrousseau/rousseau-agent/internal/cron"
	"github.com/sebastienrousseau/rousseau-agent/internal/llm/claudecli"
	"github.com/sebastienrousseau/rousseau-agent/internal/ratelimit"
	"github.com/sebastienrousseau/rousseau-agent/internal/resilience"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
	"github.com/sebastienrousseau/rousseau-agent/internal/toolgate"
	"github.com/sebastienrousseau/rousseau-agent/internal/transport"
)

// TransportHandler returns the transport.Handler each transport
// should attach to its inbound loop.
func (w *daemonWiring) TransportHandler(name string, logger *slog.Logger) transport.Handler {
	sup := w.supervisorFor(name, logger)
	h := transport.Handler(w.routerFor(name))
	h = transport.WithTurnTimeout(h, w.TurnTimeout, logger)
	h = w.turnLimiter.Wrap(h)
	h = sup.Wrap(h)
	h = resilience.Recover(h, name, logger)
	if lim, ok := w.RateLimiters[name]; ok {
		h = ratelimit.Wrap(h, lim, name, "")
	}
	r := w.routerFor(name)
	h = transport.SilenceRejected(h, r.Allowed, r.SSOEnabled(), logger)
	if !w.allowGroups[name] {
		h = transport.DropGroups(h, logger)
	}
	return h
}

// SenderAllowed returns the pre-processing gate for transport name.
func (w *daemonWiring) SenderAllowed(name string) func(from string) bool {
	r := w.routerFor(name)
	return func(from string) bool { return r.Allowed(context.Background(), from) }
}

func (w *daemonWiring) routerFor(name string) *transport.Router {
	w.supervisorMu.Lock()
	defer w.supervisorMu.Unlock()
	if r, ok := w.routers[name]; ok {
		return r
	}
	if w.routers == nil {
		w.routers = map[string]*transport.Router{}
	}
	opts := w.routerOpts
	opts.Identity = w.Identities
	opts.Transport = name
	opts.AllowGroups = w.allowGroups[name]
	r := transport.NewRouter(w.Agent, w.Concrete, w.JIDMap, w.Logger, opts)
	w.routers[name] = r
	return r
}

func allowGroupsByTransport(cfg *config.Config) map[string]bool {
	return map[string]bool{
		"telegram": cfg.Telegram.AllowGroups,
		"slack":    cfg.Slack.AllowGroups,
		"discord":  cfg.Discord.AllowGroups,
		"signal":   cfg.Signal.AllowGroups,
		"matrix":   cfg.Matrix.AllowGroups,
		"imessage": cfg.IMessage.AllowGroups,
	}
}

func (w *daemonWiring) supervisorFor(name string, logger *slog.Logger) *transport.Supervisor {
	w.supervisorMu.Lock()
	defer w.supervisorMu.Unlock()
	if sup, ok := w.supervisors[name]; ok {
		return sup
	}
	if w.supervisors == nil {
		w.supervisors = map[string]*transport.Supervisor{}
	}
	sup := transport.NewSupervisor(
		control.NewRegistry(control.RegistryOptions{Bus: w.Progress}),
		logger,
	)
	w.supervisors[name] = sup
	return sup
}

// startCron starts a cron scheduler using w.CronStore, w.turnLimiter,
// persistent cron leases (when supported by w.CronStore), and Delivery.
func (w *daemonWiring) startCron(ctx context.Context, delivery rcron.Delivery, logger *slog.Logger) (func(), error) {
	leases, ok := w.CronStore.(rcron.LeaseStore)
	if !ok {
		leases = rcron.NewMemoryLeaseStore()
	}
	scheduler := rcron.New(rcron.Config{
		Store:       w.CronStore,
		Runner:      &rcron.ProviderRunner{Provider: w.Provider},
		Delivery:    delivery,
		AcquireTurn: w.turnLimiter.Acquire,
		Leases:      leases,
		Logger:      logger,
	})
	if err := scheduler.Start(ctx); err != nil {
		return nil, err
	}
	shutdown := func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = scheduler.Shutdown(sctx) //nolint:errcheck // best-effort shutdown
	}
	return shutdown, nil
}

func policyBridgeEnabled(cfg *config.Config) bool {
	return (cfg.Provider == "" || cfg.Provider == "claudecli") && !cfg.ClaudeCLI.DisablePolicyHook
}

func startPolicyBridge(ctx context.Context, provider agent.Provider, ag *agent.Agent, logger *slog.Logger) (*toolgate.Server, error) {
	cp, ok := provider.(*claudecli.Provider)
	if !ok {
		return nil, fmt.Errorf("policy bridge: provider is %T, not *claudecli.Provider; cannot install the hook", provider)
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("policy bridge: locate rousseau binary: %w", err)
	}
	gate, err := toolgate.Listen(func(dctx context.Context, req toolgate.Request) toolgate.Response {
		d, reason := ag.DecideExternal(dctx, agent.ApprovalRequest{
			ToolName: req.ToolName, Input: req.ToolInput, SessionID: req.SessionID,
		})
		return toolgate.Response{Allow: d == agent.DecisionAllow, Reason: reason}
	}, toolgateDecisionTimeout, logger)
	if err != nil {
		return nil, fmt.Errorf("policy bridge: %w", err)
	}
	settings, err := toolgate.HookSettings(
		shellQuote(exe)+" hook pre-tool-use --socket "+shellQuote(gate.Path()), toolgateClaudeTimeout)
	if err != nil {
		_ = gate.Close() //nolint:errcheck // rollback
		return nil, fmt.Errorf("policy bridge: %w", err)
	}
	cp.SetSettings(settings)
	go gate.Serve(ctx)
	logger.Info("policy_bridge.started", slog.String("socket", gate.Path()))
	return gate, nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

type idleSessionEraser interface {
	EraseIdleSessions(ctx context.Context, cutoff time.Time) (sqlitestore.EraseReport, error)
}

func runSessionRetention(ctx context.Context, store idleSessionEraser, ttl, interval time.Duration, logger *slog.Logger) {
	prune := func() {
		rep, err := store.EraseIdleSessions(ctx, time.Now().Add(-ttl))
		if err != nil {
			logger.Error("state.session_retention_failed", slog.String("err", err.Error()))
			return
		}
		if len(rep.SessionIDs) == 0 {
			return
		}
		files, err := claudecli.EraseTranscripts(rep.SessionIDs)
		if err != nil {
			logger.Error("state.session_retention_transcripts_failed", slog.String("err", err.Error()))
		}
		logger.Info("state.session_retention",
			slog.Int("sessions", len(rep.SessionIDs)),
			slog.Int("transcripts", files),
			slog.Duration("ttl", ttl))
	}
	prune()
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			prune()
		}
	}
}
