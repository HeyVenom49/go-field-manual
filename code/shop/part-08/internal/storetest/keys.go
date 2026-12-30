package storetest

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/you/dukaan/checkout"
)

// RunKeys checks idempotency key storage.
func RunKeys(t *testing.T, newKeys func(t *testing.T) checkout.Keys) {
	ctx := context.Background()
	h1, h2 := []byte("request-1"), []byte("request-2")

	t.Run("NewThenDone", func(t *testing.T) {
		k := newKeys(t)
		if id, err := k.ClaimKey(ctx, "cust_1", "a", h1); id != "" || err != nil {
			t.Fatalf("new key: %q %v", id, err)
		}
		if _, err := k.ClaimKey(ctx, "cust_1", "a", h1); !errors.Is(err, checkout.ErrKeyInFlight) {
			t.Errorf("while placing: err = %v, want ErrKeyInFlight", err)
		}
		if err := k.CompleteKey(ctx, "cust_1", "a", "ord_1"); err != nil {
			t.Fatal(err)
		}
		if id, err := k.ClaimKey(ctx, "cust_1", "a", h1); id != "ord_1" || err != nil {
			t.Errorf("done: %q %v, want ord_1", id, err)
		}
		if _, err := k.ClaimKey(ctx, "cust_1", "a", h2); !errors.Is(err, checkout.ErrKeyReused) {
			t.Errorf("other request: err = %v, want ErrKeyReused", err)
		}
		if id, err := k.ClaimKey(ctx, "cust_2", "a", h2); id != "" || err != nil {
			t.Errorf("another customer's key: %q %v, want new", id, err)
		}
	})

	t.Run("ConcurrentClaimOneWins", func(t *testing.T) {
		k := newKeys(t)
		var won, waiting atomic.Int32
		var wg sync.WaitGroup
		for range 10 { // ten taps on "pay" at the same moment
			wg.Go(func() {
				id, err := k.ClaimKey(ctx, "cust_1", "tap", h1)
				switch {
				case id == "" && err == nil:
					won.Add(1)
				case errors.Is(err, checkout.ErrKeyInFlight):
					waiting.Add(1)
				default:
					t.Errorf("ClaimKey = %q, %v", id, err)
				}
			})
		}
		wg.Wait()
		if won.Load() != 1 || waiting.Load() != 9 {
			t.Errorf("%d claims won and %d waited; want exactly 1 and 9", won.Load(), waiting.Load())
		}
	})

	t.Run("ReleaseLetsRetry", func(t *testing.T) {
		k := newKeys(t)
		k.ClaimKey(ctx, "cust_1", "a", h1)
		if err := k.ReleaseKey(ctx, "cust_1", "a"); err != nil {
			t.Fatal(err)
		}
		if id, err := k.ClaimKey(ctx, "cust_1", "a", h2); id != "" || err != nil {
			t.Errorf("after release: %q %v, want new", id, err)
		}
	})
}
