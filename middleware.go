package throttle

import (
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
)

// KeyFunc returns the key that identifies the client making r, such as an API
// key or user ID. Verify the value first, or clients can invent new keys to get
// fresh limits. Return "" to fall back to the client IP.
type KeyFunc func(r *http.Request) string

// Middleware wraps next with rate limiting. Each request costs one token.
// keyFn may be nil to limit by IP. Rejected requests get 429 with a
// Retry-After header. If the limiter returns an error, the request is let
// through.
func Middleware(rl RateLimiter, keyFn KeyFunc, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var key string
		if keyFn != nil {
			key = keyFn(r)
		}

		// Prefixes stop a custom key from colliding with someone's IP address.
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

// clientIP returns the address of the connection without its port. Behind a
// proxy, this is the proxy's address, not the end user's.
func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
