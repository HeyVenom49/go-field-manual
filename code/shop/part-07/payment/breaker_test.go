package payment

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBreakerOpensAndProbes(t *testing.T) {
	now := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)
	s := &script{errs: []error{ErrUnavailable}}
	b := &Breaker{Next: s, Now: func() time.Time { return now }}
	ctx := context.Background()

	for i := range 5 { // closed: every call reaches the provider
		if _, err := b.Charge(ctx, "k", 100); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if _, err := b.Charge(ctx, "k", 100); !errors.Is(err, ErrOpen) || s.calls != 5 {
		t.Fatalf("6th call: %v after %d provider calls; want ErrOpen without calling", err, s.calls)
	}

	now = now.Add(31 * time.Second) // half-open: one probe goes through
	if _, err := b.Charge(ctx, "k", 100); !errors.Is(err, ErrUnavailable) || s.calls != 6 {
		t.Fatalf("probe: %v, %d calls", err, s.calls)
	}
	if _, err := b.Charge(ctx, "k", 100); !errors.Is(err, ErrOpen) {
		t.Fatalf("after a failed probe the breaker must open again: %v", err)
	}

	now = now.Add(31 * time.Second)
	s.errs = []error{nil} // the provider is back
	if _, err := b.Charge(ctx, "k", 100); err != nil {
		t.Fatalf("probe after recovery: %v", err)
	}
	for range 3 {
		if _, err := b.Charge(ctx, "k", 100); err != nil {
			t.Fatalf("closed again: %v", err)
		}
	}
}

func TestBreakerIgnoresDeclines(t *testing.T) {
	s := &script{errs: []error{errors.New("card declined")}}
	b := &Breaker{Next: s}
	for range 10 {
		b.Charge(context.Background(), "k", 100)
	}
	if s.calls != 10 {
		t.Errorf("declines opened the breaker after %d calls: a declined card means the provider is working", s.calls)
	}
}
