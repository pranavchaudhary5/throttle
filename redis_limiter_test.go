package throttle

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// TestRedisLimiterSharesLimit checks that two limiters (like two app copies)
// share one bucket in Redis.
func TestRedisLimiterSharesLimit(t *testing.T) {
	ctx := context.Background()
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer client.Close()

	// skip, rather than fail, if Valkey isn't running
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available:", err)
	}

	a := NewRedisLimiter(client, 5, 0.001) // very slow refill
	b := NewRedisLimiter(client, 5, 0.001)

	// a new key every run, so old data can't affect the test
	key := fmt.Sprint("test:", time.Now().UnixNano())
	defer client.Del(ctx, "throttle:"+key)

	// 10 requests, switching between the two limiters
	allowed := 0
	for i := 0; i < 10; i++ {
		l := a
		if i%2 == 1 {
			l = b
		}
		res, err := l.Allow(ctx, key, 1)
		if err != nil {
			t.Fatal(err)
		}
		if res.Allowed {
			allowed++
		}
	}

	if allowed != 5 {
		t.Fatalf("allowed %d, want 5", allowed)
	}
}

// TestRedisLimiterDown checks both choices for when Redis can't be reached.
func TestRedisLimiterDown(t *testing.T) {
	ctx := context.Background()
	client := redis.NewClient(&redis.Options{Addr: "localhost:1"}) // nothing there
	defer client.Close()

	l := NewRedisLimiter(client, 5, 1)

	// default: report the error, so the caller can let the request through
	if _, err := l.Allow(ctx, "ravi", 1); err == nil {
		t.Fatal("want an error")
	}

	// FailClosed: reject the request
	l.FailClosed = true
	res, err := l.Allow(ctx, "ravi", 1)
	if err != nil || res.Allowed {
		t.Fatalf("got allowed=%v err=%v, want a rejection", res.Allowed, err)
	}
}
