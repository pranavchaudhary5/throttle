// Package algos holds the rate limiting algorithms used by throttle.
package algos

import (
	"sync"
	"time"
)

// Bucket is a token bucket for a single client. It starts full, each request
// spends tokens, and tokens come back at a steady rate. It is safe for use by
// many goroutines. Create one with New.
type Bucket struct {
	// mu guards tokens and lastRefill.
	mu sync.Mutex
	// capacity is the most tokens the bucket can hold (the burst size).
	capacity float64
	// refillRate is the number of tokens added per second.
	refillRate float64
	// tokens is the number available as of lastRefill.
	tokens float64
	// lastRefill is when tokens were last added.
	lastRefill time.Time
}

// New returns a full Bucket. now is the starting time for refills.
// It panics if capacity or refillRate is not greater than 0.
func New(capacity, refillRate float64, now time.Time) *Bucket {
	if capacity <= 0 || refillRate <= 0 {
		panic("capacity and refillRate must be greater than 0")
	}
	return &Bucket{
		capacity:   capacity,
		refillRate: refillRate,
		tokens:     capacity,
		lastRefill: now,
	}
}

// Allow tries to spend cost tokens at time now. It returns whether the request
// is allowed, the tokens left, and, if rejected, how long to wait before there
// are enough. A cost larger than the capacity can never be allowed.
func (b *Bucket) Allow(now time.Time, cost float64) (bool, float64, time.Duration) {
	//lock and unlock
	b.mu.Lock()
	defer b.mu.Unlock()

	// Lazy refill: add the tokens earned since the last refill, up to capacity.
	// No background timer is needed.
	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * b.refillRate
		if b.tokens > b.capacity {
			b.tokens = b.capacity
		}
		b.lastRefill = now
	}

	// Enough tokens: spend them.
	if b.tokens >= cost {
		b.tokens -= cost
		return true, b.tokens, 0
	}

	// Not enough tokens: work out how long until there are.
	wait := (cost - b.tokens) / b.refillRate
	return false, b.tokens, time.Duration(wait * float64(time.Second))
}

// LastUsed returns when the bucket was last refilled. Cleanup uses it to find
// idle buckets.
func (b *Bucket) LastUsed() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lastRefill
}
