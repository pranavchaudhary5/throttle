package throttle

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"time"
)

func Middleware(rl RateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		allowed, remaining, retryAfter := rl.Allow(ip, time.Now(), 1)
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
