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

type blockingRunner struct {
	started chan struct{}
}

func (b *blockingRunner) RunOnce(ctx context.Context, _ string) (string, error) {
	close(b.started)
	<-ctx.Done()
	return "", ctx.Err()
}

type noopCronStore struct{}

func (*noopCronStore) List(context.Context) ([]sqlitestore.CronJob, error) { return nil, nil }
func (*noopCronStore) RecordRun(context.Context, string, time.Time) error  { return nil }

func TestScheduler_FireCancelsOnStartContextShutdown(t *testing.T) {
	runner := &blockingRunner{started: make(chan struct{})}
	var acquired, released atomic.Int32
	s := New(Config{
		Store:        &noopCronStore{},
		Runner:       runner,
		PollInterval: time.Hour,
		AcquireTurn: func(context.Context) (func(), error) {
			acquired.Add(1)
			return func() { released.Add(1) }, nil
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	require.NoError(t, s.Start(ctx))
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.fire(sqlitestore.CronJob{ID: "j1", Name: "cancel-me", Prompt: "hi"})
	}()

	<-runner.started
	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fire did not return promptly after scheduler context cancelled")
	}
	assert.Equal(t, int32(1), acquired.Load())
	assert.Equal(t, int32(1), released.Load())
	require.NoError(t, s.Shutdown(context.Background()))
}
