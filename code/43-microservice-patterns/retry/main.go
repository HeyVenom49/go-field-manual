// Retries done right: only for transient errors, only for idempotent
// operations, with exponential backoff, full jitter and a cap. Sleeping is
// injected so the demo is instant and its output repeatable.
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

type HTTPError struct{ Status int }

func (e HTTPError) Error() string { return fmt.Sprintf("HTTP %d", e.Status) }

func retryable(err error) bool {
	var he HTTPError
	if errors.As(err, &he) {
		return he.Status == 429 || he.Status == 502 || he.Status == 503 || he.Status == 504
	}
	return errors.Is(err, context.DeadlineExceeded) // a timeout is worth one more try
}

type Retrier struct {
	Attempts int
	Base     time.Duration
	Max      time.Duration
	Rand     *rand.Rand
	Sleep    func(context.Context, time.Duration) error
}

func (r Retrier) Do(ctx context.Context, op func() error) error {
	var err error
	for attempt := range r.Attempts {
		if err = op(); err == nil || !retryable(err) {
			return err
		}
		if attempt == r.Attempts-1 {
			break
		}
		backoff := min(r.Max, r.Base<<attempt)               // 100ms, 200ms, 400ms, … capped
		wait := time.Duration(r.Rand.Int64N(int64(backoff))) // full jitter: random in [0, backoff)
		fmt.Printf("    attempt %d failed (%v), waiting %v\n", attempt+1, err, wait.Round(time.Millisecond))
		if err := r.Sleep(ctx, wait); err != nil {
			return err // the caller's deadline wins
		}
	}
	return fmt.Errorf("after %d attempts: %w", r.Attempts, err)
}

func main() {
	r := Retrier{
		Attempts: 4, Base: 100 * time.Millisecond, Max: time.Second,
		Rand:  rand.New(rand.NewPCG(1, 2)), // seeded only so the demo prints the same waits
		Sleep: func(context.Context, time.Duration) error { return nil },
	}
	ctx := context.Background()

	fmt.Println("GET /inventory (idempotent), flaky then OK:")
	n := 0
	err := r.Do(ctx, func() error {
		n++
		if n < 3 {
			return HTTPError{503}
		}
		return nil
	})
	fmt.Println("  result:", err, "after", n, "calls")

	fmt.Println("GET /inventory, 400 Bad Request:")
	n = 0
	err = r.Do(ctx, func() error { n++; return HTTPError{400} })
	fmt.Println("  result:", err, "after", n, "call (not retryable)")

	fmt.Println("GET /inventory, down the whole time:")
	err = r.Do(ctx, func() error { return HTTPError{503} })
	fmt.Println("  result:", err)

	// POST /payments is NOT idempotent: retry only with an Idempotency-Key the
	// server honors, or a 503 after a timeout might charge the customer twice.
}
