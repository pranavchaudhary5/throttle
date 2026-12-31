# throttle

![Tests](https://github.com/pranavchaudhary5/throttle/actions/workflows/test.yml/badge.svg)
[![Go Reference](https://pkg.go.dev/badge/github.com/pranavchaudhary5/throttle.svg)](https://pkg.go.dev/github.com/pranavchaudhary5/throttle)
![License](https://img.shields.io/github/license/pranavchaudhary5/throttle)
![Version](https://img.shields.io/github/v/tag/pranavchaudhary5/throttle)

A token bucket rate limiter for Go. Use it as a library inside your app, or run it as a standalone HTTP service that any language can call.

- In-memory limiter for a single copy of an app
- Redis/Valkey limiter so several copies share one limit
- `net/http` middleware with your own choice of key
- Standalone server

## Architecture

```mermaid
flowchart LR
    Client -->|HTTP request| App["Go application<br/>(throttle middleware)"]
    Other["Any-language application"] -->|POST /allow| Server["throttle server"]

    App --> Lim{"Limiter backend"}
    Server --> Redis[("Redis / Valkey<br/>shared buckets")]

    Lim -->|single instance| Mem[("In-memory buckets")]
    Lim -->|multiple instances| Redis
```

## How it works

Each client gets a bucket of tokens. A request spends one token, and tokens come back at a steady rate. The **capacity** is the largest burst allowed, and the **refill rate** is the long-term requests per second.

## Install

```bash
go get github.com/pranavchaudhary5/throttle
```

Requires the Go version listed in `go.mod` or newer.

## Library

```go
package main

import (
    "log"
    "net/http"
    "time"

    "github.com/pranavchaudhary5/throttle"
)

func main() {
    // bursts of 10, then 2 requests per second
    limiter := throttle.NewLimiter(10, 2)
    limiter.StartCleanup(time.Minute, 10*time.Minute)

    orders := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("your orders\n"))
    })

    // nil means: identify clients by IP
    http.Handle("/orders", throttle.Middleware(limiter, nil, orders))
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Rejected requests get `429 Too Many Requests` with a `Retry-After` header.

### Choosing the key

Pass a function to limit by something other than IP. If it returns `""`, the IP is used.

```go
byAPIKey := func(r *http.Request) string {
    return r.Header.Get("X-API-Key")
}

http.Handle("/orders", throttle.Middleware(limiter, byAPIKey, orders))
```

**Verify keys before limiting by them.** Otherwise a client can send a new made-up key each time and get a fresh limit.

### Sharing limits with Redis

```go
// import "github.com/redis/go-redis/v9"
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
limiter := throttle.NewRedisLimiter(client, 10, 2)
```

Use it with `Middleware` in the same way. No cleanup is needed, because idle keys expire.

If Redis can't be reached, requests are **let through** by default. To block them instead (for login or OTP routes, for example):

```go
limiter.FailClosed = true
```

## Standalone server

The server needs Redis or Valkey.

```bash
go run ./cmd/server -capacity 5 -rate 1
```

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:9000` | Address to listen on |
| `-redis` | `localhost:6379` | Redis address |
| `-capacity` | `5` | Bucket size |
| `-rate` | `1` | Tokens per second |
| `-fail-closed` | `false` | Reject requests if Redis is down |

Ask whether a request is allowed:

```bash
curl -X POST "localhost:9000/allow?key=ravi"
```

```json
{"allowed":true,"remaining":4,"retry_after":0}
```

`retry_after` is in seconds. A blocked request still returns HTTP `200` with `"allowed":false`; your app decides what to do. A missing key returns `400`. Your app should also decide what to do if the server itself is unreachable.

## Limitations

- In-memory limits reset on restart and aren't shared between copies of an app.
- All keys on one limiter share the same capacity and rate. Use a separate in-memory limiter for a route that needs its own.
- With Redis, limiters on the same database share buckets for the same key, so different limits there would interfere.
- Behind a proxy, IP limiting sees the proxy's address.
- The server has no authentication. Keep it on a private network.
- For `StartCleanup`, keep the idle time at least `capacity / rate` seconds, or clients get a fresh limit early.
- A goroutine started by `StartCleanup` can't be stopped.

## Benchmark

Intel Core i5-1335U, Linux, Valkey on the same machine:

| Limiter | Time per check | Allocations |
|---|---|---|
| In memory | 52 ns | 0 |
| In memory, parallel on one key | 173 ns | 0 |
| Redis/Valkey, sequential | 41 µs | 27 |

A Redis server on another machine will be slower because of network latency.

Run with `go test -run='^$' -bench=. -benchmem` (the Redis benchmark needs a server on `localhost:6379`).

## Tests

```bash
go test -race ./...
```

The test for the shared Redis limit is skipped if Redis isn't running on `localhost:6379`.

## License

MIT. See `LICENSE`.