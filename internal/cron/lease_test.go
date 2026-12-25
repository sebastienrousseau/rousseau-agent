package cron

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

type countingRunner struct {
	calls atomic.Int32
}

func (r *countingRunner) RunOnce(_ context.Context, _ string) (string, error) {
	r.calls.Add(1)
	return "done", nil
}

func TestScheduler_SharedLeaseFiresOnceAcrossReplicas(t *testing.T) {
	leases := NewMemoryLeaseStore()
	r1 := &countingRunner{}
	r2 := &countingRunner{}
	s1 := New(Config{Store: &noopCronStore{}, Runner: r1, Leases: leases})
	s2 := New(Config{Store: &noopCronStore{}, Runner: r2, Leases: leases})

	job := sqlitestore.CronJob{ID: "job-1", Name: "nightly", Prompt: "ping"}
	s1.fire(job)
	s2.fire(job)

	assert.Equal(t, int32(1), r1.calls.Load()+r2.calls.Load(), "two replicas sharing one lease store must fire once per slot")
}

func TestMemoryLeaseStore_ExpiresAfterTTL(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	m := NewMemoryLeaseStore()
	m.now = func() time.Time { return now }

	ok, err := m.TryAcquireLease(context.Background(), "j1", now, time.Minute)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = m.TryAcquireLease(context.Background(), "j1", now, time.Minute)
	require.NoError(t, err)
	assert.False(t, ok)

	now = now.Add(2 * time.Minute)
	ok, err = m.TryAcquireLease(context.Background(), "j1", now.Add(-2*time.Minute), time.Minute)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestScheduler_SyncPersistsNextRun(t *testing.T) {
	ctx := context.Background()
	s, err := sqlitestore.Open(ctx, ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() }) //nolint:errcheck // test cleanup
	cs, err := sqlitestore.NewCronStore(ctx, s)
	require.NoError(t, err)
	require.NoError(t, cs.Put(ctx, sqlitestore.CronJob{
		ID: "j1", Name: "daily", CronExpr: "0 9 * * *", Prompt: "hi", Enabled: true,
	}))

	sched := New(Config{Store: cs, Runner: &countingRunner{}, Leases: cs})
	require.NoError(t, sched.Start(ctx))
	t.Cleanup(func() { _ = sched.Shutdown(context.Background()) }) //nolint:errcheck // test cleanup

	jobs, err := cs.List(ctx)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	assert.NotNil(t, jobs[0].NextRunAt)
}
