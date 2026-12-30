// Per-client rate limiting: a token bucket per API key, refilled over time.
// (golang.org/x/time/rate provides a production-grade limiter; see Topic 26.)
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // tokens per second
	burst   float64
	now     func() time.Time
}

func (l *limiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens < 1 {
		wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
		return false, wait
	}
	b.tokens--
	return true, 0
}

func (l *limiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key") // or the client IP for anonymous traffic
		if ok, wait := l.allow(key); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds()+0.999)))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	clock := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) // a fake clock keeps the demo exact
	l := &limiter{buckets: map[string]*bucket{}, rate: 1, burst: 3, now: func() time.Time { return clock }}
	h := l.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	call := func(key string) {
		req := httptest.NewRequest("GET", "/search", nil)
		req.Header.Set("X-API-Key", key)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		extra := ""
		if ra := rec.Header().Get("Retry-After"); ra != "" {
			extra = " Retry-After: " + ra
		}
		fmt.Printf("  %s → %d%s\n", key, rec.Code, extra)
	}
	fmt.Println("burst of 4 from one client (burst=3, 1 token/s):")
	for range 4 {
		call("client-a")
	}
	fmt.Println("another client has its own bucket:")
	call("client-b")
	clock = clock.Add(2 * time.Second)
	fmt.Println("2 seconds later:")
	call("client-a")
}
