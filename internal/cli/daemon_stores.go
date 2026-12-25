package cli

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/identity"
	"github.com/sebastienrousseau/rousseau-agent/internal/llm/claudecli"
	"github.com/sebastienrousseau/rousseau-agent/internal/observability"
	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
	"github.com/sebastienrousseau/rousseau-agent/internal/state"
)

// daemonStores groups the persistent stores and background retention
// goroutines opened during assembleDaemon.
type daemonStores struct {
	concrete       SearchableStore
	sessions       state.Store
	identities     identity.Resolver
	jidMap         JIDMapI
	claudeCache    ClaudeSessionCacheI
	costStore      SessionCostStoreI
	cronStore      CronStoreI
	turnJournal    turnJournal
	reliability    reliability.Recorder
	stopBackground func()
}

func (s *daemonStores) close() {
	if s.stopBackground != nil {
		s.stopBackground()
	}
	if s.sessions != nil {
		_ = s.sessions.Close() //nolint:errcheck // rollback cleanup
	}
}

// openDaemonStores opens the base store, every driver-agnostic extension
// store, the reliability fan-out recorder, and background retention loops.
func openDaemonStores(ctx context.Context, cfg *config.Config, provider agent.Provider, logger *slog.Logger) (*daemonStores, error) {
	concrete, err := openSearchableStore(ctx, cfg.State)
	if err != nil {
		return nil, err
	}
	ds := &daemonStores{concrete: concrete, sessions: concrete}
	if err := openExtensionStores(ctx, ds); err != nil {
		ds.close()
		return nil, err
	}
	if cc, ok := provider.(*claudecli.Provider); ok {
		cc.WithCache(ds.claudeCache)
	}
	if err := setupReliabilityAndRetention(ctx, cfg, ds, logger); err != nil {
		ds.close()
		return nil, err
	}
	return ds, nil
}

func openExtensionStores(ctx context.Context, ds *daemonStores) error {
	var err error
	if ds.identities, err = openIdentityStore(ctx, ds.concrete); err != nil {
		return err
	}
	if ds.jidMap, err = openJIDMap(ctx, ds.concrete); err != nil {
		return err
	}
	if ds.claudeCache, err = openClaudeSessionCache(ctx, ds.concrete); err != nil {
		return err
	}
	if ds.costStore, err = openSessionCostStore(ctx, ds.concrete); err != nil {
		return err
	}
	ds.cronStore, err = openCronStore(ctx, ds.concrete)
	return err
}

func setupReliabilityAndRetention(ctx context.Context, cfg *config.Config, ds *daemonStores, logger *slog.Logger) error {
	relAgg := reliability.NewAggregator(0)
	relStore, err := openReliabilitySampleStore(ctx, ds.concrete, logger)
	if err != nil {
		return fmt.Errorf("cli: open reliability store: %w", err)
	}
	relProm := reliability.NewPrometheusRecorder(observability.Registry)
	recorders := []reliability.Recorder{relAgg, relProm}
	if relStore != nil {
		recorders = append(recorders, relStore)
	}
	ds.reliability = reliability.NewMultiRecorder(recorders...)

	bgCtx, bgCancel := context.WithCancel(ctx)
	var bgWG sync.WaitGroup
	ds.stopBackground = func() { bgCancel(); bgWG.Wait() }
	if pr, ok := relStore.(reliability.Pruner); ok {
		bgWG.Add(1)
		go func() {
			defer bgWG.Done()
			reliability.RunPruner(bgCtx, pr, reliability.PruneConfig{Logger: logger})
		}()
	}
	startSessionRetentionLoop(bgCtx, &bgWG, cfg.State, ds.concrete, logger)

	if j, jerr := openTurnJournal(ctx, ds.concrete); jerr != nil {
		logger.Warn("turn_journal.unavailable", slog.String("err", jerr.Error()))
	} else {
		ds.turnJournal = j
	}
	return nil
}

func startSessionRetentionLoop(ctx context.Context, wg *sync.WaitGroup, cfg config.StateConfig, concrete SearchableStore, logger *slog.Logger) {
	if cfg.SessionTTL <= 0 {
		return
	}
	eraser, ok := concrete.(idleSessionEraser)
	if !ok {
		logger.Warn("state.session_ttl_unsupported",
			slog.String("driver", driverName(cfg)),
			slog.String("effect", "sessions are kept until deleted"))
		return
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		runSessionRetention(ctx, eraser, cfg.SessionTTL, 6*time.Hour, logger)
	}()
}
