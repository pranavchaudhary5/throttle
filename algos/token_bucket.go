// initial
package algos

import (
	"sync"
	"time"
)

// data type
type Bucket struct {
	mu         sync.Mutex
	capacity   float64
	refillRate float64
	tokens     float64
	lastRefill time.Time
}

// constructor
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

// algorithm
func (b *Bucket) Allow(now time.Time, cost float64) (bool, float64, time.Duration) {
	//lock and unlock
	b.mu.Lock()
	defer b.mu.Unlock()

	//finding remaining tokens using elapsed time (lazy refill)
	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * b.refillRate
		if b.tokens > b.capacity {
			b.tokens = b.capacity
		}
		b.lastRefill = now
	}

	//check and spend tokens (approve)
	if b.tokens >= cost {
		b.tokens -= cost
		return true, b.tokens, 0
	}

	//compute retry time (reject)
	wait := (cost - b.tokens) / b.refillRate
	return false, b.tokens, time.Duration(wait * float64(time.Second))
}

// method to return last refill for idle cleanup
func (b *Bucket) LastUsed() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lastRefill
}
