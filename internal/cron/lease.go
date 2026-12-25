package cron

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// LeaseStore coordinates single-fire execution of a scheduled job across
// replicas for a given schedule slot. TryAcquireLease returns (true, nil)
// for the first replica to claim (jobID, slot) before ttl expires, and
// (false, nil) for subsequent replicas claiming the same slot.
type LeaseStore interface {
	TryAcquireLease(ctx context.Context, jobID string, slot time.Time, ttl time.Duration) (bool, error)
}

// MemoryLeaseStore is an in-process LeaseStore safe for concurrent use
// by multiple schedulers sharing a process or test harness.
type MemoryLeaseStore struct {
	mu     sync.Mutex
	leases map[string]time.Time
	now    func() time.Time
}

// NewMemoryLeaseStore constructs a MemoryLeaseStore.
func NewMemoryLeaseStore() *MemoryLeaseStore {
	return &MemoryLeaseStore{
		leases: map[string]time.Time{},
		now:    time.Now,
	}
}

// TryAcquireLease claims (jobID, slot) for ttl if unclaimed or expired.
func (m *MemoryLeaseStore) TryAcquireLease(_ context.Context, jobID string, slot time.Time, ttl time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	key := fmt.Sprintf("%s@%d", jobID, slot.UTC().Unix())
	if exp, ok := m.leases[key]; ok && now.Before(exp) {
		return false, nil
	}
	m.leases[key] = now.Add(ttl)
	return true, nil
}
