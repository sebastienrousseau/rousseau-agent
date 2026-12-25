package transport

import (
	"context"
	"math/rand/v2"
	"time"
)

// defaultBackoffSchedule matches the WhatsApp reconnect cadence
// (5s, 15s, 30s, 60s) capped at 60 seconds.
var defaultBackoffSchedule = []time.Duration{
	5 * time.Second,
	15 * time.Second,
	30 * time.Second,
	60 * time.Second,
}

// Backoff tracks consecutive transport reconnect failures and sleeps
// along a bounded exponential-like schedule with +/-20% jitter.
type Backoff struct {
	schedule []time.Duration
	attempt  int
	jitter   func(time.Duration) time.Duration
	after    func(time.Duration) <-chan time.Time
}

// DefaultBackoff returns b if non-nil, or a fresh NewBackoff().
func DefaultBackoff(b *Backoff) *Backoff {
	if b != nil {
		return b
	}
	return NewBackoff()
}

// NewBackoff returns a Backoff using the default 5s, 15s, 30s, 60s
// schedule with +/-20% uniform jitter.
func NewBackoff() *Backoff {
	return NewBackoffWithSchedule(defaultBackoffSchedule)
}

// NewBackoffWithSchedule returns a Backoff using a caller-supplied
// delay schedule with +/-20% uniform jitter.
func NewBackoffWithSchedule(schedule []time.Duration) *Backoff {
	return &Backoff{
		schedule: schedule,
		jitter:   defaultJitter,
		after:    time.After,
	}
}

func defaultJitter(base time.Duration) time.Duration {
	if base <= 0 {
		return 0
	}
	// Uniform in [0.8*base, 1.2*base].
	spread := int64(base) / 5
	if spread <= 0 {
		return base
	}
	offset := rand.Int64N(2*spread+1) - spread //nolint:gosec // reconnect jitter is non-cryptographic
	return base + time.Duration(offset)
}

// Next advances the failure counter and returns the next jittered delay.
func (b *Backoff) Next() time.Duration {
	sched := b.schedule
	if len(sched) == 0 {
		sched = defaultBackoffSchedule
	}
	idx := b.attempt
	if idx >= len(sched) {
		idx = len(sched) - 1
	}
	b.attempt++
	base := sched[idx]
	if b.jitter != nil {
		return b.jitter(base)
	}
	return base
}

// Reset clears the failure counter after a healthy session or poll.
func (b *Backoff) Reset() {
	b.attempt = 0
}

// Wait blocks for the next backoff delay or returns ctx.Err() if ctx
// is cancelled first.
func (b *Backoff) Wait(ctx context.Context) error {
	afterFn := b.after
	if afterFn == nil {
		afterFn = time.After
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-afterFn(b.Next()):
		return nil
	}
}
