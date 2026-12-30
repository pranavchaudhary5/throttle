package throttle

import (
	"context"
	"sync"
	"time"

	"github.com/pranavchaudhary5/throttle/algos"
)

// data structure
type Limiter struct {
	mu         sync.Mutex
	buckets    map[string]*algos.Bucket
	capacity   float64
	refillRate float64
}

// constructor
func NewLimiter(capacity, refillRate float64) *Limiter {
	if capacity <= 0 || refillRate <= 0 {
		panic("capacity and refillRate must be greater than 0")
	}
	return &Limiter{
		buckets:    make(map[string]*algos.Bucket),
		capacity:   capacity,
		refillRate: refillRate,
	}
}

// Allow satisfies the RateLimiter interface.
// The in-memory limiter never fails, so the error is always nil.
func (l *Limiter) Allow(ctx context.Context, key string, cost float64) (Result, error) {
	ok, remaining, retry := l.allowAt(key, time.Now(), cost)
	return Result{Allowed: ok, Remaining: remaining, RetryAfter: retry}, nil
}

// algo (takes the time as input, so tests can fake it)
func (l *Limiter) allowAt(key string, now time.Time, cost float64) (bool, float64, time.Duration) {
	l.mu.Lock()
	b, ok := l.buckets[key]
	if !ok {
		b = algos.New(l.capacity, l.refillRate, now)
		l.buckets[key] = b
	}
	l.mu.Unlock()

	return b.Allow(now, cost)
}

// cleanup method removes idle buckets
func (l *Limiter) Cleanup(now time.Time, maxIdle time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for key, b := range l.buckets {
		if now.Sub(b.LastUsed()) > maxIdle {
			delete(l.buckets, key)
		}
	}
}

// cleanup function caller
func (l *Limiter) StartCleanup(every, maxIdle time.Duration) {
	go func() {
		for now := range time.Tick(every) {
			l.Cleanup(now, maxIdle)
		}
	}()
}
