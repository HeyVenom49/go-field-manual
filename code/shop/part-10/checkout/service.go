package checkout

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/you/dukaan/order"
)

// Service turns a cart into a paid order.
type Service struct {
	Store    Store
	Payments Payments
	Now      func() time.Time // nil means time.Now; tests pass a fixed clock
	NewID    func() string    // nil means a random ID like "ord_3f9c…"

	// PaymentTimeout is the longest a charge may take. Zero means 3s.
	PaymentTimeout time.Duration

	// Keys makes Checkout idempotent (Topic 43). nil means no keys.
	Keys Keys
}

// place prices the lines from the store, reserves the stock, charges
// the customer and marks the order paid. If the payment fails, the stock
// goes back and the order is cancelled. key makes a retried payment safe.
func (s *Service) place(ctx context.Context, customerID string, lines []order.Line, key string) (order.Order, error) {
	if len(lines) == 0 {
		return order.Order{}, ErrEmptyCart
	}
	priced, err := Quote(ctx, s.Store, lines)
	if err != nil {
		return order.Order{}, err
	}

	o := order.Order{ID: s.newID(), CustomerID: customerID, Lines: priced, Status: order.Pending}
	o.Total = o.Sum()
	o.Touch(s.now())
	if err := s.Store.PlaceOrder(ctx, o); err != nil {
		return order.Order{}, fmt.Errorf("checkout: %w", err)
	}

	if key == "" {
		key = o.ID
	}
	payCtx, cancel := context.WithTimeout(ctx, s.paymentTimeout())
	defer cancel()
	if _, err := s.Payments.Charge(payCtx, key, o.Total); err != nil {
		// Give the stock back. If that fails too, report both errors.
		if cerr := s.Store.SetStatus(ctx, o.ID, order.Cancelled); cerr != nil {
			return order.Order{}, fmt.Errorf("%w: %w (and cancelling failed: %w)", ErrPayment, err, cerr)
		}
		return order.Order{}, fmt.Errorf("%w: %w", ErrPayment, err)
	}
	if err := s.Store.SetStatus(ctx, o.ID, order.Paid); err != nil {
		return order.Order{}, fmt.Errorf("checkout: mark paid: %w", err)
	}
	o.Status = order.Paid
	return o, nil
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) newID() string {
	if s.NewID != nil {
		return s.NewID()
	}
	b := make([]byte, 8)
	rand.Read(b) // crypto/rand: order IDs shouldn't be guessable
	return "ord_" + hex.EncodeToString(b)
}

func (s *Service) paymentTimeout() time.Duration {
	if s.PaymentTimeout > 0 {
		return s.PaymentTimeout
	}
	return 3 * time.Second
}
