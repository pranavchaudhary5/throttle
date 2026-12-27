package throttle

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"time"
)

// KeyFunc picks the key used to identify a client.
type KeyFunc func(r *http.Request) string

func Middleware(rl RateLimiter, keyFn KeyFunc, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var key string
		if keyFn != nil {
			key = keyFn(r)
		}

		if key != "" {
			key = "custom:" + key
		} else {
			key = "ip:" + clientIP(r)
		}

		allowed, remaining, retryAfter := rl.Allow(key, time.Now(), 1)
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(int(remaining)))

		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
