package throttle

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestKeysAreIndependent checks that one key running out does not affect another.
func TestKeysAreIndependent(t *testing.T) {
	now := time.Now()
	l := NewLimiter(1, 1)

	l.allowAt("ravi", now, 1) // uses Ravi's only token

	if ok, _, _ := l.allowAt("ravi", now, 1); ok {
		t.Fatal("ravi should be rejected")
	}
	if ok, _, _ := l.allowAt("priya", now, 1); !ok {
		t.Fatal("priya should be allowed")
	}
}

// TestCleanupRemovesIdleBuckets checks that only buckets idle too long are removed.
func TestCleanupRemovesIdleBuckets(t *testing.T) {
	start := time.Now()
	l := NewLimiter(5, 1)

	l.allowAt("ravi", start, 1)
	l.allowAt("priya", start.Add(9*time.Minute), 1)

	l.Cleanup(start.Add(11*time.Minute), 10*time.Minute)

	if _, ok := l.buckets["ravi"]; ok {
		t.Fatal("ravi should be removed")
	}
	if _, ok := l.buckets["priya"]; !ok {
		t.Fatal("priya should still be there")
	}
}

// TestNewKeyGetsFullBucket checks that a first request is made against a full bucket.
func TestNewKeyGetsFullBucket(t *testing.T) {
	now := time.Now()
	l := NewLimiter(5, 1)

	ok, remaining, _ := l.allowAt("ravi", now, 1)
	if !ok || remaining != 4 {
		t.Fatalf("got ok=%v remaining=%v, want true and 4", ok, remaining)
	}
}

// TestLimiterConcurrent checks that concurrent requests never exceed capacity.
func TestLimiterConcurrent(t *testing.T) {
	now := time.Now()
	l := NewLimiter(10, 1)

	var wg sync.WaitGroup
	var allowed atomic.Int64

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _, _ := l.allowAt("ravi", now, 1); ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != 10 {
		t.Fatalf("allowed %d, want 10", got)
	}
}
