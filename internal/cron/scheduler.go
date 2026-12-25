// Package cron runs stored CronJob entries on their configured
// schedule, executes their prompt through an agent.Provider, and
// hands the reply to a transport-agnostic Delivery function.
//
// The scheduler is designed to be started by a long-running daemon
// (rousseau whatsapp) alongside a Sender it can deliver through, but
// nothing in this package imports internal/transport — the delivery
// contract is a single function type.
package cron

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	rcron "github.com/robfig/cron/v3"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/progress"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

// Delivery is called with the destination identifier (a WhatsApp JID,
// a Telegram chat id — the meaning is transport-specific) and the
// finished reply. Returning an error is logged; the scheduler retries
// on the next tick, not immediately.
type Delivery func(ctx context.Context, target, body string) error

// TurnRunner runs one prompt against a fresh Session and returns the
// final assistant text. Provided so the scheduler stays independent
// of agent.Agent's exact shape.
type TurnRunner interface {
	// RunOnce executes a single prompt as if it were the sole user
	// message in a fresh session. Implementations own the provider
	// interaction and return the final assistant text.
	RunOnce(ctx context.Context, prompt string) (string, error)
}

// Store is the narrow persistence surface the scheduler
// consumes. Kept in this package so callers can wire in either
// sqlite.CronStore or postgres.CronStore — both satisfy this
// interface trivially since their method signatures + shared
// CronJob type were designed identical during the §2.4a port.
type Store interface {
	List(ctx context.Context) ([]sqlitestore.CronJob, error)
	RecordRun(ctx context.Context, id string, at time.Time) error
}

// Config bundles the scheduler's collaborators.
type Config struct {
	// Store is the persistent job catalogue.
	Store Store
	// Runner executes a single prompt.
	Runner TurnRunner
	// Delivery ships the reply to the configured target. Nil disables
	// delivery — useful for tests that only care that runs fired.
	Delivery Delivery
	// PollInterval controls how often the scheduler re-syncs the job
	// list from the store. Zero uses 60s. New jobs created via the CLI
	// become live within one poll interval.
	PollInterval time.Duration
	// Logger receives structured events. Nil uses slog.Default().
	Logger *slog.Logger
	// Progress, when non-nil, receives live progress events for each
	// firing job, keyed on the job's DeliverTo target — which is the
	// same key the transport subscribes with, so a scheduled job that
	// takes minutes announces itself instead of arriving out of
	// nowhere. Jobs with no delivery target publish nothing.
	Progress progress.Publisher
	// AcquireTurn, when non-nil, gates cron fires through the daemon's
	// shared turn concurrency limiter. Returning an error skips the fire.
	AcquireTurn func(ctx context.Context) (release func(), err error)
	// Leases, when non-nil, prevents duplicate fires across replicas for
	// the same schedule slot.
	Leases LeaseStore
}

// Scheduler is the running cron loop.
type Scheduler struct {
	cfg     Config
	logger  *slog.Logger
	cron    *rcron.Cron
	mu      sync.Mutex
	runCtx  context.Context
	entries map[string]rcron.EntryID // jobID → entry id
	stopped bool
}

// New constructs a Scheduler. Call Start to launch the goroutines.
func New(cfg Config) *Scheduler {
	if cfg.PollInterval == 0 {
		cfg.PollInterval = 60 * time.Second
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	return &Scheduler{
		cfg:     cfg,
		logger:  cfg.Logger,
		cron:    rcron.New(),
		entries: map[string]rcron.EntryID{},
	}
}

// Start begins ticking. It blocks only briefly to sync the initial job
// list from the store; the actual scheduling runs on a background
// goroutine owned by the underlying cron library. Stop when ctx is
// cancelled or Shutdown is called.
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	s.runCtx = ctx
	s.mu.Unlock()
	if err := s.sync(ctx); err != nil {
		return err
	}
	s.cron.Start()
	go s.pollLoop(ctx)
	s.logger.Info("cron.started", slog.Duration("poll_interval", s.cfg.PollInterval))
	return nil
}

// Shutdown stops firing jobs and waits for in-flight runs to finish.
// Safe to call multiple times.
func (s *Scheduler) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return nil
	}
	s.stopped = true
	s.mu.Unlock()

	done := s.cron.Stop()
	select {
	case <-done.Done():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Scheduler) pollLoop(ctx context.Context) {
	t := time.NewTicker(s.cfg.PollInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := s.sync(ctx); err != nil {
				s.logger.Warn("cron.sync_failed", slog.String("err", err.Error()))
			}
		}
	}
}

// sync reconciles the running cron entries with the job table. Enabled
// jobs get a live entry; disabled or deleted ones lose theirs.
func (s *Scheduler) sync(ctx context.Context) error {
	jobs, err := s.cfg.Store.List(ctx)
	if err != nil {
		return err
	}

	live := make(map[string]sqlitestore.CronJob, len(jobs))
	for _, j := range jobs {
		if j.Enabled {
			live[j.ID] = j
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Remove entries whose job disappeared or was disabled.
	for id, entry := range s.entries {
		if _, keep := live[id]; !keep {
			s.cron.Remove(entry)
			delete(s.entries, id)
		}
	}

	// Add entries for jobs newly enabled or seen for the first time.
	for id, job := range live {
		if _, exists := s.entries[id]; exists {
			continue
		}
		entryID, err := s.cron.AddFunc(job.CronExpr, func() {
			s.fire(job)
		})
		if err != nil {
			s.logger.Warn("cron.schedule_failed",
				slog.String("job", job.Name),
				slog.String("expr", job.CronExpr),
				slog.String("err", err.Error()))
			continue
		}
		s.entries[id] = entryID
		s.recordNextRun(ctx, id, entryID)
		s.logger.Info("cron.scheduled",
			slog.String("job", job.Name),
			slog.String("expr", job.CronExpr))
	}
	return nil
}

type nextRunSetter interface {
	SetNextRun(ctx context.Context, id string, next time.Time) error
}

func (s *Scheduler) recordNextRun(ctx context.Context, id string, entryID rcron.EntryID) {
	setter, ok := s.cfg.Store.(nextRunSetter)
	if !ok {
		return
	}
	entry := s.cron.Entry(entryID)
	next := entry.Next
	if next.IsZero() && entry.Schedule != nil {
		next = entry.Schedule.Next(time.Now().UTC())
	}
	if !next.IsZero() {
		_ = setter.SetNextRun(ctx, id, next) //nolint:errcheck // best-effort next_run persistence
	}
}

func (s *Scheduler) baseContext() context.Context {
	s.mu.Lock()
	ctx := s.runCtx
	s.mu.Unlock()
	if ctx != nil {
		return ctx
	}
	return context.Background()
}

func (s *Scheduler) claimLease(ctx context.Context, job sqlitestore.CronJob) bool {
	if s.cfg.Leases == nil {
		return true
	}
	slot := time.Now().UTC().Truncate(time.Minute)
	ok, err := s.cfg.Leases.TryAcquireLease(ctx, job.ID, slot, 5*time.Minute)
	if err != nil {
		s.logger.Warn("cron.lease_error", slog.String("job", job.Name), slog.String("err", err.Error()))
		return false
	}
	if !ok {
		s.logger.Debug("cron.lease_held", slog.String("job", job.Name))
	}
	return ok
}

func (s *Scheduler) acquireSlot(ctx context.Context, job sqlitestore.CronJob) (func(), bool) {
	if !s.claimLease(ctx, job) {
		return nil, false
	}
	if s.cfg.AcquireTurn == nil {
		return func() {}, true
	}
	release, err := s.cfg.AcquireTurn(ctx)
	if err != nil {
		s.logger.Warn("cron.turn_limit_cancelled", slog.String("job", job.Name), slog.String("err", err.Error()))
		return nil, false
	}
	if release == nil {
		return func() {}, true
	}
	return release, true
}

// fire runs a single scheduled job. It derives its bounded context from
// the scheduler's running context so daemon shutdown cancels in-flight
// jobs instead of waiting up to 5 minutes.
func (s *Scheduler) fire(job sqlitestore.CronJob) {
	ctx, cancel := context.WithTimeout(s.baseContext(), 5*time.Minute)
	defer cancel()

	release, ok := s.acquireSlot(ctx, job)
	if !ok {
		return
	}
	defer release()

	start := time.Now()
	s.logger.Info("cron.firing", slog.String("job", job.Name))
	s.publish(ctx, job, progress.Event{Kind: progress.KindCronStarted, Text: job.Name})

	ctx = progress.WithKey(ctx, job.DeliverTo)
	reply, err := s.cfg.Runner.RunOnce(ctx, job.Prompt)
	elapsed := time.Since(start)
	if err != nil {
		// The error can embed a child process's output (claude CLI
		// provider), so chat gets a ref and the log gets the detail.
		ref := progress.NewRef()
		s.logger.Error("cron.run_failed",
			slog.String("job", job.Name),
			slog.String("ref", ref),
			slog.String("err", err.Error()),
			slog.Duration("elapsed", elapsed))
		s.publish(ctx, job, progress.Event{
			Kind:    progress.KindError,
			Text:    job.Name,
			Err:     progress.FailureText(ref),
			Ref:     ref,
			Elapsed: elapsed,
		})
		return
	}

	if s.cfg.Delivery != nil && job.DeliverTo != "" && reply != "" {
		if err := s.cfg.Delivery(ctx, job.DeliverTo, reply); err != nil {
			s.logger.Error("cron.delivery_failed",
				slog.String("job", job.Name),
				slog.String("target", job.DeliverTo),
				slog.String("err", err.Error()))
			return
		}
	}

	if err := s.cfg.Store.RecordRun(ctx, job.ID, time.Now().UTC()); err != nil {
		s.logger.Warn("cron.record_failed",
			slog.String("job", job.Name),
			slog.String("err", err.Error()))
	}
	s.logger.Info("cron.completed",
		slog.String("job", job.Name),
		slog.Duration("elapsed", elapsed),
		slog.Int("reply_len", len(reply)))
	s.publish(ctx, job, progress.Event{
		Kind:    progress.KindCronFinished,
		Text:    job.Name,
		Elapsed: elapsed,
	})
}

// publish emits a progress event for a firing job. Jobs without a
// delivery target have nowhere to show progress, so they publish
// nothing rather than filling a bus nobody reads.
func (s *Scheduler) publish(ctx context.Context, job sqlitestore.CronJob, ev progress.Event) {
	if s.cfg.Progress == nil || job.DeliverTo == "" {
		return
	}
	ev.Key = job.DeliverTo
	progress.Emit(ctx, s.cfg.Progress, ev)
}

// ProviderRunner is the default TurnRunner: it wraps an agent.Provider
// and runs each cron prompt as a one-shot Session with a synthetic
// session id.
type ProviderRunner struct {
	Provider     agent.Provider
	SystemPrompt string
}

// RunOnce satisfies TurnRunner.
func (p *ProviderRunner) RunOnce(ctx context.Context, prompt string) (string, error) {
	if p.Provider == nil {
		return "", errors.New("cron: nil provider")
	}
	sess := agent.NewSession("cron:" + time.Now().UTC().Format("2006-01-02T15:04:05Z"))
	sess.Append(agent.NewUserText(prompt))
	req := agent.Request{
		SessionID: sess.ID,
		System:    p.SystemPrompt,
		Messages:  sess.Messages,
	}
	resp, err := p.Provider.Complete(ctx, req)
	if err != nil {
		return "", fmt.Errorf("cron: provider: %w", err)
	}
	for _, c := range resp.Message.Content {
		if c.Kind == agent.ContentText && c.Text != "" {
			return c.Text, nil
		}
	}
	return "", nil
}
