// Package throttle is a token bucket rate limiter. Limits can be kept in memory
// (Limiter) or shared through Redis (RedisLimiter), and Middleware applies them
// to HTTP handlers.
package throttle

import (
	"context"
	"time"
)

// Result is the answer to one rate limit check.
type Result struct {
	// Allowed reports whether the request may go ahead.
	Allowed bool
	// Remaining is the number of tokens left.
	Remaining float64
	// RetryAfter is how long to wait after a rejection.
	RetryAfter time.Duration
}

// RateLimiter is implemented by any limiter that Middleware can use.
type RateLimiter interface {
	// Allow spends cost tokens for key. An error means the check could not be done.
	Allow(ctx context.Context, key string, cost float64) (Result, error)
}

// Fails to compile if Limiter stops matching the interface.
var _ RateLimiter = (*Limiter)(nil)
