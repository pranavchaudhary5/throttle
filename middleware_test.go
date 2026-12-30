package throttle

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestMiddlewareLimitsByIP checks limiting by IP, ignoring the port.
func TestMiddlewareLimitsByIP(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := Middleware(NewLimiter(1, 0.001), nil, ok) // 1 request, very slow refill

	send := func(addr string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	if w := send("1.1.1.1:1000"); w.Code != http.StatusOK {
		t.Fatalf("first request: got %d, want 200", w.Code)
	}

	// same IP, different port: must share the bucket
	w := send("1.1.1.1:2000")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: got %d, want 429", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After header")
	}

	// different IP: has its own bucket
	if w := send("2.2.2.2:1000"); w.Code != http.StatusOK {
		t.Fatalf("other IP: got %d, want 200", w.Code)
	}
}

// TestMiddlewareCustomKey checks that each custom key has its own limit.
func TestMiddlewareCustomKey(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	byAPIKey := func(r *http.Request) string { return r.Header.Get("X-API-Key") }
	h := Middleware(NewLimiter(1, 0.001), byAPIKey, ok)

	send := func(apiKey string) int {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-API-Key", apiKey)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}

	if send("abc") != 200 || send("abc") != 429 {
		t.Fatal("same key should share one limit")
	}
	if send("xyz") != 200 {
		t.Fatal("different key should have its own limit")
	}
}
