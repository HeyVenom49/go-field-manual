package retry

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// Inside synctest.Test the clock is fake: 7 seconds of backoff take no real
// time, and the measured duration is exact, so the test is fast and stable.
func TestBackoffSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		start := time.Now()
		err := Do(context.Background(), 4, time.Second, func() error {
			calls++
			return errors.New("temporarily unavailable")
		})
		if err == nil || calls != 4 {
			t.Fatalf("calls = %d, err = %v; want 4 calls and an error", calls, err)
		}
		if got := time.Since(start); got != 7*time.Second { // 1s + 2s + 4s
			t.Errorf("waited %v, want exactly 7s", got)
		}
	})
}

func TestCancelStopsWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error)
		go func() { done <- Do(ctx, 10, time.Minute, func() error { return errors.New("down") }) }()

		synctest.Wait() // Do is now blocked in its first backoff wait
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	})
}
