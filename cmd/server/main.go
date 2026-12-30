// Command server runs throttle as a standalone HTTP service backed by Redis.
//
// Ask it with POST /allow?key=NAME. It replies with JSON holding allowed,
// remaining and retry_after (seconds). It has no authentication, so keep it on a
// private network.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"

	"github.com/pranavchaudhary5/throttle"
	"github.com/redis/go-redis/v9"
)

func main() {
	// settings, so users don't have to edit the code
	addr := flag.String("addr", "127.0.0.1:9000", "address to listen on")
	redisAddr := flag.String("redis", "localhost:6379", "Redis address")
	capacity := flag.Float64("capacity", 5, "bucket size")
	rate := flag.Float64("rate", 1, "tokens per second")
	failClosed := flag.Bool("fail-closed", false, "block if Redis is down")
	flag.Parse()

	client := redis.NewClient(&redis.Options{Addr: *redisAddr})
	limiter := throttle.NewRedisLimiter(client, *capacity, *rate)
	limiter.FailClosed = *failClosed

	// other apps ask: POST /allow?key=ravi
	http.HandleFunc("POST /allow", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key is required", http.StatusBadRequest)
			return
		}

		res, err := limiter.Allow(r.Context(), key, 1)
		if err != nil {
			// an error here means "fail open": say yes, but log it
			log.Println("rate limiter:", err)
			res.Allowed = true
		}

		// send the answer back as JSON
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"allowed":     res.Allowed,
			"remaining":   int(res.Remaining),
			"retry_after": res.RetryAfter.Seconds(),
		})
	})

	log.Println("listening on", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
