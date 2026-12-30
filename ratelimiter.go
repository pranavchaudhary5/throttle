package throttle

import (
	"context"
	"time"
)

type Result struct {
	Allowed    bool
	Remaining  float64
	RetryAfter time.Duration
}

type RateLimiter interface {
	Allow(ctx context.Context, key string, cost float64) (Result, error)
}

var _ RateLimiter = (*Limiter)(nil)
