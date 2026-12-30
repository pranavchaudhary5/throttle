package throttle

import (
	"context"
	"sync"
	"time"

	"github.com/pranavchaudhary5/throttle/algos"
)

// Limiter is an in-memory rate limiter with one token bucket per key.
// Counts are lost on restart and are not shared between copies of an app;
// use RedisLimiter for that. Create one with NewLimiter.
type Limiter struct {
	// mu guards the buckets map. Each bucket has its own lock for its tokens.
	mu         sync.Mutex
	buckets    map[string]*algos.Bucket
	capacity   float64
	refillRate float64
}

// NewLimiter returns a Limiter whose buckets hold capacity tokens and refill at
// refillRate tokens per second. It panics if either is not greater than 0.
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

// Allow spends cost tokens from the bucket for key. It implements RateLimiter.
// The in-memory limiter cannot fail, so the error is always nil.
func (l *Limiter) Allow(ctx context.Context, key string, cost float64) (Result, error) {
	ok, remaining, retry := l.allowAt(key, time.Now(), cost)
	return Result{Allowed: ok, Remaining: remaining, RetryAfter: retry}, nil
}

// allowAt is Allow with the time passed in, so tests can control it.
func (l *Limiter) allowAt(key string, now time.Time, cost float64) (bool, float64, time.Duration) {
	l.mu.Lock()
	b, ok := l.buckets[key]
	if !ok {
		b = algos.New(l.capacity, l.refillRate, now)
		l.buckets[key] = b
	}
	// Unlock before spending tokens, so one key does not hold up the others.
	l.mu.Unlock()

	return b.Allow(now, cost)
}

// Cleanup removes buckets that have been idle for longer than maxIdle.
// Keep maxIdle at least capacity/refillRate seconds: a removed key comes back
// with a full bucket, so a shorter value lets clients reset their limit early.
func (l *Limiter) Cleanup(now time.Time, maxIdle time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for key, b := range l.buckets {
		if now.Sub(b.LastUsed()) > maxIdle {
			delete(l.buckets, key)
		}
	}
}

// StartCleanup runs Cleanup in the background at the interval given by every,
// which must be greater than 0. The goroutine runs until the program exits, so
// call this once per Limiter.
func (l *Limiter) StartCleanup(every, maxIdle time.Duration) {
	go func() {
		for now := range time.Tick(every) {
			l.Cleanup(now, maxIdle)
		}
	}()
}
