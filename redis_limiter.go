package throttle

import (
	"context"
	_ "embed" // needed for the go:embed line below
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Put the Lua file's text into this variable when the program is built,
// so users of the library don't need to copy the .lua file around.
//
//go:embed token_bucket.lua
var tokenBucketLua string

// NewScript sends the script once, then calls it by its short ID.
var tokenBucketScript = redis.NewScript(tokenBucketLua)

// RedisLimiter keeps the buckets in Redis, so all app copies share them.
type RedisLimiter struct {
	client     *redis.Client
	capacity   float64
	refillRate float64

	// FailClosed decides what happens if Redis can't be reached:
	// false = let requests through, true = block them.
	FailClosed bool
}

// Fails to compile if RedisLimiter stops matching the interface.
var _ RateLimiter = (*RedisLimiter)(nil)

// NewRedisLimiter creates a limiter that uses the given Redis connection.
func NewRedisLimiter(client *redis.Client, capacity, refillRate float64) *RedisLimiter {
	if capacity <= 0 || refillRate <= 0 {
		panic("capacity and refillRate must be greater than 0")
	}
	return &RedisLimiter{client: client, capacity: capacity, refillRate: refillRate}
}

// Allow runs the Lua script for this key.
func (l *RedisLimiter) Allow(ctx context.Context, key string, cost float64) (Result, error) {
	// don't let a slow Redis hold up the request for long
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	// "throttle:" keeps our keys apart from other data in Redis
	reply, err := tokenBucketScript.Run(ctx, l.client,
		[]string{"throttle:" + key},    // KEYS
		l.capacity, l.refillRate, cost, // ARGV
	).Slice()
	if err != nil {
		return l.onError(fmt.Errorf("redis: %w", err))
	}

	// the script returns {allowed, tokens, retry seconds}
	allowed := reply[0].(int64) == 1

	// tokens and retry come back as text, so turn them into numbers
	remaining, err := strconv.ParseFloat(reply[1].(string), 64)
	if err != nil {
		return l.onError(err)
	}
	retry, err := strconv.ParseFloat(reply[2].(string), 64)
	if err != nil {
		return l.onError(err)
	}

	return Result{
		Allowed:    allowed,
		Remaining:  remaining,
		RetryAfter: time.Duration(retry * float64(time.Second)),
	}, nil
}

// onError applies the FailClosed choice.
func (l *RedisLimiter) onError(err error) (Result, error) {
	if l.FailClosed {
		log.Println("rate limiter, blocking request:", err)
		return Result{Allowed: false, RetryAfter: time.Second}, nil
	}
	// the middleware lets the request through when it gets an error
	return Result{}, err
}
