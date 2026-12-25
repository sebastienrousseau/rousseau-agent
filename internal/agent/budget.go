package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/pricing"
)

// ErrDailyBudgetExceeded is returned when a sender has reached their
// configured agent.budget.per_sender_usd_per_day ceiling for the UTC day.
var ErrDailyBudgetExceeded = errors.New("agent: daily USD budget exceeded")

// DailyBudget tracks and enforces a per-sender daily USD spend ceiling
// (resetting at UTC midnight). A zero or negative limit disables enforcement.
type DailyBudget struct {
	limit float64
	mu    sync.Mutex
	spend map[string]dailySpend
}

type dailySpend struct {
	day   string
	total float64
}

// NewDailyBudget returns a DailyBudget enforcing perSenderUSDPerDay.
// Zero or negative disables enforcement.
func NewDailyBudget(perSenderUSDPerDay float64) *DailyBudget {
	return &DailyBudget{
		limit: perSenderUSDPerDay,
		spend: map[string]dailySpend{},
	}
}

// Check returns ErrDailyBudgetExceeded when sender has already spent at
// least the daily limit on now's UTC date.
func (b *DailyBudget) Check(sender string, now time.Time) error {
	if b == nil || b.limit <= 0 {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	day := now.UTC().Format("2006-01-02")
	cur := b.spend[sender]
	if cur.day != day {
		return nil
	}
	if cur.total >= b.limit {
		return fmt.Errorf("%w: %s spent $%.4f / $%.4f today", ErrDailyBudgetExceeded, sender, cur.total, b.limit)
	}
	return nil
}

// Add records usd spent by sender on now's UTC date and returns the new
// daily total for that sender.
func (b *DailyBudget) Add(sender string, usd float64, now time.Time) float64 {
	if b == nil || usd <= 0 {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	day := now.UTC().Format("2006-01-02")
	cur := b.spend[sender]
	if cur.day != day {
		cur = dailySpend{day: day}
	}
	cur.total += usd
	b.spend[sender] = cur
	return cur.total
}

func budgetKey(s *Session) string {
	if s.Sender != "" {
		return s.Sender
	}
	return s.ID
}

func (a *Agent) checkDailyBudget(s *Session) error {
	if a.opts.DailyBudget == nil {
		return nil
	}
	err := a.opts.DailyBudget.Check(budgetKey(s), time.Now())
	if err != nil {
		a.logger.Warn("agent.daily_budget_exceeded",
			slog.String("sender", budgetKey(s)),
			slog.String("err", err.Error()),
		)
	}
	return err
}

func (a *Agent) recordTurnCost(ctx context.Context, s *Session, resp Response) {
	if a.opts.CostRecorder != nil {
		evt := CostEvent{
			SessionID: s.ID,
			Provider:  a.provider.Name(),
			Model:     resp.Model,
			Usage:     resp.Usage,
		}
		if rerr := a.opts.CostRecorder.Record(ctx, evt); rerr != nil {
			a.logger.Warn("agent.cost_record_failed",
				slog.String("session_id", s.ID),
				slog.String("err", rerr.Error()),
			)
		}
	}
	if a.opts.DailyBudget != nil {
		if cost, _ := pricing.Estimate(resp.Usage, resp.Model, nil); cost > 0 {
			a.opts.DailyBudget.Add(budgetKey(s), cost, time.Now())
		}
	}
}
