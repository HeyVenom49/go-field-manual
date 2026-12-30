package checkout

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/you/dukaan/order"
)

var (
	ErrKeyReused   = errors.New("checkout: this Idempotency-Key was used for a different order")
	ErrKeyInFlight = errors.New("checkout: an order with this Idempotency-Key is still being placed")
)

// Keys remembers idempotency keys: which request each key was used for,
// and the order it made.
type Keys interface {
	// ClaimKey records a customer's key. For a new key it returns "" and
	// the caller places the order. For a key seen with the same request,
	// it returns that order's ID (ErrKeyInFlight if it isn't placed
	// yet). For a key seen with a different request: ErrKeyReused.
	ClaimKey(ctx context.Context, customerID, key string, requestHash []byte) (orderID string, err error)
	CompleteKey(ctx context.Context, customerID, key, orderID string) error
	// ReleaseKey forgets an unfinished key, so a failed order can be retried.
	ReleaseKey(ctx context.Context, customerID, key string) error
}

// Checkout places an order at most once per idempotency key. A phone
// on a bad network may send "place my order" twice; the second time gets
// the first order back instead of a second order and a second charge.
// With no Keys, or no key, it just places the order.
func (s *Service) Checkout(ctx context.Context, customerID string, lines []order.Line, key string) (order.Order, error) {
	if s.Keys == nil || key == "" {
		return s.place(ctx, customerID, lines, key)
	}
	id, err := s.Keys.ClaimKey(ctx, customerID, key, requestHash(customerID, lines))
	if err != nil {
		return order.Order{}, err
	}
	if id != "" {
		return s.Store.GetOrder(ctx, id) // the same request again: the same answer
	}
	// Two customers may pick the same key, so the payment provider gets
	// one that includes the customer.
	o, err := s.place(ctx, customerID, lines, customerID+":"+key)
	// WithoutCancel: record the outcome even if the client has gone away,
	// or the key would stay "in flight" forever.
	bg := context.WithoutCancel(ctx)
	if err != nil {
		s.Keys.ReleaseKey(bg, customerID, key) // nothing was charged: let them try again
		return o, err
	}
	if err := s.Keys.CompleteKey(bg, customerID, key, o.ID); err != nil {
		return o, fmt.Errorf("checkout: order %s placed, but saving its key failed: %w", o.ID, err)
	}
	return o, nil
}

// requestHash fingerprints a request, to spot a key reused for a
// different cart.
func requestHash(customerID string, lines []order.Line) []byte {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n", customerID)
	for _, l := range lines {
		fmt.Fprintf(h, "%s %d\n", l.SKU, l.Qty)
	}
	return h.Sum(nil)
}
