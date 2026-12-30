package ratelimit

import (
	"testing"
	"time"
)

// fakeClock lets tests move time by hand: no sleeps, no flakiness.
type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func newClock() *fakeClock { return &fakeClock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)} }

func allowN(l Limiter, key string, n int) int {
	ok := 0
	for range n {
		if l.Allow(key) {
			ok++
		}
	}
	return ok
}

func TestTokenBucketAllowsBurstThenRefills(t *testing.T) {
	clk := newClock()
	tb := NewTokenBucket(5, 1, clk.Now) // burst 5, 1 token/second
	if got := allowN(tb, "u1", 8); got != 5 {
		t.Fatalf("burst: %d allowed, want 5", got)
	}
	clk.Advance(2 * time.Second)
	if got := allowN(tb, "u1", 5); got != 2 {
		t.Fatalf("after 2s: %d allowed, want 2 (refilled 2 tokens)", got)
	}
	clk.Advance(time.Hour)
	if got := allowN(tb, "u1", 10); got != 5 {
		t.Fatalf("after a long idle: %d allowed, want 5 (capped at burst)", got)
	}
}

func TestTokenBucketFractionalRefill(t *testing.T) {
	clk := newClock()
	tb := NewTokenBucket(1, 2, clk.Now) // 2 tokens/second = one every 500ms
	tb.Allow("u")
	clk.Advance(400 * time.Millisecond)
	if tb.Allow("u") {
		t.Fatal("allowed after 400ms; a token needs 500ms")
	}
	clk.Advance(100 * time.Millisecond)
	if !tb.Allow("u") {
		t.Fatal("denied after 500ms")
	}
}

func TestSlidingWindowNoBoundaryBurst(t *testing.T) {
	clk := newClock()
	sw := NewSlidingWindow(3, time.Minute, clk.Now)
	clk.Advance(59 * time.Second)
	if got := allowN(sw, "u1", 3); got != 3 {
		t.Fatalf("first 3: %d", got)
	}
	// A fixed window would reset at 60s and allow 3 more right away
	// (6 requests in 2 seconds). The sliding window still sees the 3.
	clk.Advance(2 * time.Second)
	if got := allowN(sw, "u1", 3); got != 0 {
		t.Fatalf("2s later: %d allowed, want 0", got)
	}
	clk.Advance(58 * time.Second) // the first 3 are now older than a minute
	if got := allowN(sw, "u1", 5); got != 3 {
		t.Fatalf("a minute later: %d allowed, want 3", got)
	}
}

func TestKeysAreIndependent(t *testing.T) {
	clk := newClock()
	for name, l := range map[string]Limiter{
		"token bucket":   NewTokenBucket(2, 1, clk.Now),
		"sliding window": NewSlidingWindow(2, time.Minute, clk.Now),
	} {
		allowN(l, "noisy", 10)
		if got := allowN(l, "quiet", 2); got != 2 {
			t.Errorf("%s: quiet user got %d of 2", name, got)
		}
	}
}

func TestFixedWindowHasBoundaryBurst(t *testing.T) {
	clk := newClock()
	fw := NewFixedWindow(3, time.Minute, clk.Now)
	clk.Advance(59 * time.Second)
	a := allowN(fw, "u1", 3)
	clk.Advance(2 * time.Second) // a new window starts at 60s
	b := allowN(fw, "u1", 3)
	if a+b != 6 {
		t.Fatalf("got %d+%d", a, b)
	}
	t.Logf("fixed window allowed %d requests within 2 seconds (limit is 3/minute)", a+b)
}
