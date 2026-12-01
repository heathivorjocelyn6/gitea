package webhook

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestIdempotencyManagerConcurrent(t *testing.T) {
	mgr := NewIdempotencyManager()
	const key = "external-check-run-123"
	const goroutineCount = 10

	var wg sync.WaitGroup
	var successCount int64
	var mu sync.Mutex

	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := context.Background()
			if mgr.TryLock(ctx, key) {
				// Simulate work
				time.Sleep(10 * time.Millisecond)
				mu.Lock()
				successCount++
				mu.Unlock()
				mgr.Unlock(key)
			}
		}()
	}
	wg.Wait()

	if successCount != 1 {
		t.Fatalf("expected exactly one successful lock acquisition, got %d", successCount)
	}
}