package main

import (
	"log"
	"net/http"
	"time"

	"github.com/pranavchaudhary5/throttle"
)

func main() {
	l := throttle.NewLimiter(5, 1)
	l.StartCleanup(time.Minute, 10*time.Minute)

	hello := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello\n"))
	})

	http.Handle("/hello", throttle.Middleware(l, nil, hello))
	log.Fatal(http.ListenAndServe(":8008", nil))
}
