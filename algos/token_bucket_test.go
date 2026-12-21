package algos

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Test 1: fresh bucket allows exactly capacity, then rejects
func TestFreshBucketAllowsCapacityThenRejects(t *testing.T) {
	start := time.Now()
	b := New(5, 1, start)

	for i := 0; i < 5; i++ {
		allowed, _, _ := b.Allow(start, 1)
		if !allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	allowed, _, _ := b.Allow(start, 1)
	if allowed {
		t.Fatal("6th request should be rejected")
	}
}

// Test 2: after waiting 1/refillRate seconds, exactly one more is allowed
func TestRefillAfterWaiting(t *testing.T) {
	start := time.Now()
	b := New(5, 1, start) // capacity 5, refill 1 token/sec

	for i := 0; i < 5; i++ {
		b.Allow(start, 1)
	}

	allowed, _, _ := b.Allow(start, 1)
	if allowed {
		t.Fatal("bucket should be empty")
	}

	later := start.Add(1 * time.Second)

	allowed, _, _ = b.Allow(later, 1)
	if !allowed {
		t.Fatal("should be allowed after 1 second")
	}

	allowed, _, _ = b.Allow(later, 1)
	if allowed {
		t.Fatal("second request should be rejected")
	}
}

// Test 3: idle time never pushes tokens above capacity
func TestIdleTimeNeverExceedsCapacity(t *testing.T) {
	start := time.Now()
	b := New(5, 1, start)

	for i := 0; i < 5; i++ {
		b.Allow(start, 1)
	}

	later := start.Add(100 * time.Second)

	for i := 0; i < 5; i++ {
		allowed, _, _ := b.Allow(later, 1)
		if !allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	allowed, _, _ := b.Allow(later, 1)
	if allowed {
		t.Fatal("6th request should be rejected, tokens must not exceed capacity")
	}
}

// Test 4: 100 goroutines at once never allow more than capacity
func TestConcurrentAllowNeverExceedsCapacity(t *testing.T) {
	start := time.Now()
	b := New(10, 1, start)

	var wg sync.WaitGroup
	var allowedCount int64

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			allowed, _, _ := b.Allow(start, 1)
			if allowed {
				atomic.AddInt64(&allowedCount, 1)
			}
		}()
	}

	wg.Wait()

	if allowedCount != 10 {
		t.Fatalf("expected exactly 10 allowed, got %d", allowedCount)
	}
}

// Test 5: retryAfter is correct
func TestRetryAfterIsCorrect(t *testing.T) {
	start := time.Now()
	b := New(5, 2, start) // capacity 5, refill 2 tokens/sec

	// drain the bucket
	for i := 0; i < 5; i++ {
		b.Allow(start, 1)
	}

	// rejected: empty bucket, 2 tokens/sec, so next token in 0.5s
	allowed, _, retryAfter := b.Allow(start, 1)
	if allowed {
		t.Fatal("request should be rejected")
	}
	if retryAfter != 500*time.Millisecond {
		t.Fatalf("expected retryAfter 500ms, got %v", retryAfter)
	}

	// waiting exactly retryAfter should make the next call succeed
	allowed, _, _ = b.Allow(start.Add(retryAfter), 1)
	if !allowed {
		t.Fatal("request should be allowed after waiting retryAfter")
	}
}
