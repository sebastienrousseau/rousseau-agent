package transport

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackoff_ScheduleGrowsAndCaps(t *testing.T) {
	b := NewBackoff()
	b.jitter = func(d time.Duration) time.Duration { return d }

	assert.Equal(t, 5*time.Second, b.Next())
	assert.Equal(t, 15*time.Second, b.Next())
	assert.Equal(t, 30*time.Second, b.Next())
	assert.Equal(t, 60*time.Second, b.Next())
	assert.Equal(t, 60*time.Second, b.Next())

	b.Reset()
	assert.Equal(t, 5*time.Second, b.Next())
}

func TestBackoff_DefaultJitterBounds(t *testing.T) {
	b := NewBackoff()
	for range 20 {
		b.Reset()
		got := b.Next()
		assert.GreaterOrEqual(t, got, 4*time.Second)
		assert.LessOrEqual(t, got, 6*time.Second)
	}
	assert.Equal(t, time.Duration(0), defaultJitter(0))
	assert.Equal(t, time.Nanosecond, defaultJitter(time.Nanosecond))
}

func TestBackoff_WaitUsesFakeClockAndHonoursCancel(t *testing.T) {
	var seen []time.Duration
	b := &Backoff{
		jitter: func(d time.Duration) time.Duration { return d },
		after: func(d time.Duration) <-chan time.Time {
			seen = append(seen, d)
			ch := make(chan time.Time, 1)
			ch <- time.Now()
			return ch
		},
	}

	require.NoError(t, b.Wait(context.Background()))
	require.NoError(t, b.Wait(context.Background()))
	assert.Equal(t, []time.Duration{5 * time.Second, 15 * time.Second}, seen)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b.after = func(time.Duration) <-chan time.Time { return make(chan time.Time) }
	assert.ErrorIs(t, b.Wait(ctx), context.Canceled)
}

func TestBackoff_ZeroValueDefaults(t *testing.T) {
	var b Backoff
	assert.Equal(t, 5*time.Second, b.Next())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.ErrorIs(t, b.Wait(ctx), context.Canceled)
}
