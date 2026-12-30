package payment

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/you/dukaan/money"
)

// ErrUnavailable means the provider couldn't be reached or had a problem
// on its side (a timeout, a 503). Trying again later may work. A declined
// card is different: trying again gives the same answer.
var ErrUnavailable = errors.New("payment: provider unavailable")

// Payments is anything that charges money (checkout.Payments has the
// same method; this package can't import checkout).
type Payments interface {
	Charge(ctx context.Context, key string, amount money.Paise) (string, error)
}

// Retry tries a charge again when the provider is unavailable. That's
// safe only because every charge carries an idempotency key: if the
// first try did go through, the provider returns it instead of charging
// twice.
type Retry struct {
	Next  Payments
	Tries int                                        // zero means 3
	Base  time.Duration                              // zero means 100ms
	Sleep func(context.Context, time.Duration) error // nil means a real wait; tests pass a fake
}

func (r *Retry) Charge(ctx context.Context, key string, amount money.Paise) (string, error) {
	tries, base, sleep := r.Tries, r.Base, r.Sleep
	if tries <= 0 {
		tries = 3
	}
	if base <= 0 {
		base = 100 * time.Millisecond
	}
	if sleep == nil {
		sleep = sleepCtx
	}
	for i := 0; ; i++ {
		id, err := r.Next.Charge(ctx, key, amount)
		if err == nil || !errors.Is(err, ErrUnavailable) || i == tries-1 {
			return id, err
		}
		// Exponential backoff with full jitter: wait a random time
		// between 0 and base·2^i. Random, so a thousand clients that
		// failed together don't all retry in the same millisecond.
		if err := sleep(ctx, rand.N(base<<i)); err != nil {
			return "", err
		}
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
