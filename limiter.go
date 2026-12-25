package throttle

import (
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

// algo
func (l *Limiter) Allow(key string, now time.Time, cost float64) (bool, float64, time.Duration) {
	// lock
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
