package throttle

import (
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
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

		res, err := rl.Allow(r.Context(), key, 1)
		if err != nil {
			log.Println("rate limiter:", err)
			next.ServeHTTP(w, r) // limiter is broken: let the request through
			return
		}

		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(int(res.Remaining)))

		if !res.Allowed {
			seconds := int(math.Ceil(res.RetryAfter.Seconds()))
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
