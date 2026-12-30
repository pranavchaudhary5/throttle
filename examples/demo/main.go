// Command demo is a small web app that limits its /hello route by client IP,
// using Redis. Run several copies with different -port values to see them share
// one limit.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/pranavchaudhary5/throttle"
	"github.com/redis/go-redis/v9"
)

func main() {
	// lets each copy use its own port, e.g. -port 8001
	port := flag.String("port", "8008", "port to listen on")
	flag.Parse()

	// connect to Valkey/Redis on its default port
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	// burst of 5, then 1 token every 10 seconds (slow, so it's easy to test)
	l := throttle.NewRedisLimiter(client, 5, 0.1)

	hello := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello from " + *port + "\n"))
	})

	// nil = identify clients by IP
	http.Handle("/hello", throttle.Middleware(l, nil, hello))
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
