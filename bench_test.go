package throttle

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"
)

// BenchmarkLimiterAllow measures one in-memory check.
func BenchmarkLimiterAllow(b *testing.B) {
	l := NewLimiter(1e12, 1e12) // huge limit, so nothing is rejected
	ctx := context.Background()

	for b.Loop() {
		l.Allow(ctx, "ravi", 1)
	}
}

// many requests at once on one key (shows the cost of waiting for the locks)
func BenchmarkLimiterParallel(b *testing.B) {
	l := NewLimiter(1e12, 1e12)
	ctx := context.Background()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			l.Allow(ctx, "ravi", 1)
		}
	})
}

// one check through Redis (needs Valkey running)
func BenchmarkRedisLimiter(b *testing.B) {
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer client.Close()
	l := NewRedisLimiter(client, 1e6, 1e6)
	ctx := context.Background()

	for b.Loop() {
		if _, err := l.Allow(ctx, "bench", 1); err != nil {
			b.Fatal(err)
		}
	}
}
