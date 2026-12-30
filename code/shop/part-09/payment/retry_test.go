package payment

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/you/dukaan/money"
)

// script answers each Charge with the next error in the list.
type script struct {
	errs  []error
	calls int
}

func (s *script) Charge(ctx context.Context, key string, amount money.Paise) (string, error) {
	err := s.errs[min(s.calls, len(s.errs)-1)]
	s.calls++
	if err != nil {
		return "", err
	}
	return "pay_" + key, nil
}

func noSleep(context.Context, time.Duration) error { return nil }

func TestRetryStopsOnNonRetryable(t *testing.T) {
	declined := errors.New("card declined")
	s := &script{errs: []error{declined}}
	r := &Retry{Next: s, Sleep: noSleep}
	if _, err := r.Charge(context.Background(), "k", 100); !errors.Is(err, declined) || s.calls != 1 {
		t.Errorf("declined: err %v after %d calls; want 1 call (retrying can't help)", err, s.calls)
	}
}

func TestRetryTemporaryErrors(t *testing.T) {
	s := &script{errs: []error{ErrUnavailable, ErrUnavailable, nil}}
	var waits []time.Duration
	r := &Retry{Next: s, Base: 100 * time.Millisecond, Sleep: func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)
		return nil
	}}
	if id, err := r.Charge(context.Background(), "k", 100); err != nil || id != "pay_k" || s.calls != 3 {
		t.Fatalf("got %q %v after %d calls; want success on the 3rd", id, err, s.calls)
	}
	// Full jitter: wait i is random between 0 and 100ms·2^i.
	if len(waits) != 2 || waits[0] > 100*time.Millisecond || waits[1] > 200*time.Millisecond {
		t.Errorf("waits = %v", waits)
	}

	s = &script{errs: []error{ErrUnavailable}}
	r = &Retry{Next: s, Sleep: noSleep}
	if _, err := r.Charge(context.Background(), "k", 100); !errors.Is(err, ErrUnavailable) || s.calls != 3 {
		t.Errorf("always down: %v after %d calls; want 3 tries then the error", err, s.calls)
	}
}

func TestRetryStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &script{errs: []error{ErrUnavailable}}
	r := &Retry{Next: s} // the real sleep: must notice ctx at once
	start := time.Now()
	if _, err := r.Charge(ctx, "k", 100); !errors.Is(err, context.Canceled) || time.Since(start) > 50*time.Millisecond {
		t.Errorf("err = %v after %v; want context.Canceled at once", err, time.Since(start))
	}
}
