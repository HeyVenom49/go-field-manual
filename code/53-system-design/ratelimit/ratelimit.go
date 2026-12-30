// Package ratelimit implements three classic per-key rate limiters. The
// clock is injected so behavior can be tested exactly. In a multi-instance
// service, the same algorithms run in Redis (a Lua script or INCR+EXPIRE)
// so every instance shares one count.
package ratelimit

import (
	"sync"
	"time"
)

type Limiter interface {
	Allow(key string) bool
}

// TokenBucket: each key has a bucket of up to `burst` tokens, refilled at
// `rate` tokens per second. A request spends one token. Allows short
// bursts while enforcing an average rate. (golang.org/x/time/rate is the
// production-grade single-process version.)
type TokenBucket struct {
	mu      sync.Mutex
	burst   float64
	rate    float64
	now     func() time.Time
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func NewTokenBucket(burst int, ratePerSec float64, now func() time.Time) *TokenBucket {
	return &TokenBucket{burst: float64(burst), rate: ratePerSec, now: now, buckets: map[string]*bucket{}}
}

func (l *TokenBucket) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	// Refill lazily: no background goroutine, just math on elapsed time.
	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// SlidingWindow (log): remember each request's time and allow at most
// `limit` within any window-long period. Exact, but stores one timestamp
// per allowed request.
type SlidingWindow struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	logs   map[string][]time.Time
}

func NewSlidingWindow(limit int, window time.Duration, now func() time.Time) *SlidingWindow {
	return &SlidingWindow{limit: limit, window: window, now: now, logs: map[string][]time.Time{}}
}

func (l *SlidingWindow) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	log := l.logs[key]
	cut := 0
	for cut < len(log) && now.Sub(log[cut]) >= l.window {
		cut++ // drop timestamps that left the window
	}
	log = log[cut:]
	if len(log) >= l.limit {
		l.logs[key] = log
		return false
	}
	l.logs[key] = append(log, now)
	return true
}

// FixedWindow: count requests per calendar window (e.g. per minute).
// Cheapest (one counter per key), but allows up to 2× the limit around a
// window boundary.
type FixedWindow struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	counts map[string]windowCount
}

type windowCount struct {
	start time.Time
	n     int
}

func NewFixedWindow(limit int, window time.Duration, now func() time.Time) *FixedWindow {
	return &FixedWindow{limit: limit, window: window, now: now, counts: map[string]windowCount{}}
}

func (l *FixedWindow) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	start := l.now().Truncate(l.window)
	c := l.counts[key]
	if !c.start.Equal(start) {
		c = windowCount{start: start}
	}
	if c.n >= l.limit {
		return false
	}
	c.n++
	l.counts[key] = c
	return true
}
