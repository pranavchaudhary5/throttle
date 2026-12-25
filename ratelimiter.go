package throttle

import "time"

type RateLimiter interface {
	Allow(key string, now time.Time, cost float64) (bool, float64, time.Duration)
}

// fails to compile if limiter stops matching the interface
var _ RateLimiter = (*Limiter)(nil)
