package webhook

import (
	"context"
	"sync"
	"time"
)

// IdempotencyManager provides a simple in‑memory deduplication mechanism
// for concurrent webhook deliveries. It is safe for single‑instance Gitea
// deployments and can be replaced by a distributed lock (e.g. DB advisory
// lock) if needed.
//
// Usage:
//   mgr := NewIdempotencyManager()
//   if !mgr.TryLock(ctx, externalID) {
//       // another goroutine is already processing this delivery
//       return nil // treat as already handled
//   }
//   defer mgr.Unlock(externalID)
//   // ...process webhook...
//
type IdempotencyManager struct {
	mu    sync.Mutex
	locks map[string]time.Time // key -> expiration time
	ttl   time.Duration        // how long a lock is considered valid
}

// NewIdempotencyManager creates a manager with a default TTL of 30 seconds.
func NewIdempotencyManager() *IdempotencyManager {
	return &IdempotencyManager{
		locks: make(map[string]time.Time),
		ttl:   30 * time.Second,
	}
}

// TryLock attempts to acquire a lock for the given key (e.g. external check run ID).
// It returns true if the lock was acquired, false if another goroutine already holds it.
// The lock automatically expires after the manager's TTL.
func (m *IdempotencyManager) TryLock(ctx context.Context, key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Clean up expired locks
	now := time.Now()
	for k, exp := range m.locks {
		if now.After(exp) {
			delete(m.locks, k)
		}
	}

	if _, exists := m.locks[key]; exists {
		// Already locked
		return false
	}
	// Acquire lock
	m.locks[key] = now.Add(m.ttl)
	return true
}

// Unlock releases the lock for the given key. It is safe to call even if the
// lock has already expired or was never acquired.
func (m *IdempotencyManager) Unlock(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.locks, key)
}