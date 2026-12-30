package storetest

import (
	"context"
	"errors"
	"testing"

	"github.com/you/dukaan/auth"
	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/receipt"
)

// OutboxStore is a store with an outbox and user accounts (the outbox
// message carries the customer's email).
type OutboxStore interface {
	checkout.Store
	auth.Users
	receipt.Outbox
}

// RunOutbox checks that marking an order paid queues exactly one
// "order.paid" message, in the same step, and that a message comes back
// until it's handled.
func RunOutbox(t *testing.T, newStore func(t *testing.T, seed ...catalog.Product) OutboxStore) {
	ctx := context.Background()
	setup := func(t *testing.T) OutboxStore {
		s := newStore(t, tea)
		if err := s.CreateUser(ctx, auth.User{ID: "cust_1", Email: "asha@example.com", PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
		if err := s.PlaceOrder(ctx, newOrder("ord_1", order.Line{SKU: "TEA-01", Qty: 1, Price: 25000})); err != nil {
			t.Fatal(err)
		}
		return s
	}
	collect := func(t *testing.T, s OutboxStore, result error) []receipt.Message {
		var got []receipt.Message
		if _, err := s.ProcessOutbox(ctx, 10, func(_ context.Context, m receipt.Message) error {
			got = append(got, m)
			return result
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("PaidQueuesOneMessage", func(t *testing.T) {
		s := setup(t)
		if got := collect(t, s, nil); len(got) != 0 {
			t.Fatalf("pending order queued %d messages, want 0", len(got))
		}
		if err := s.SetStatus(ctx, "ord_1", order.Paid); err != nil {
			t.Fatal(err)
		}
		got := collect(t, s, nil)
		if len(got) != 1 || got[0].OrderID != "ord_1" || got[0].To != "asha@example.com" {
			t.Fatalf("messages = %+v, want one for ord_1 to asha", got)
		}
		if again := collect(t, s, nil); len(again) != 0 {
			t.Errorf("a handled message came back: %+v", again)
		}
	})

	t.Run("FailedMessageComesBack", func(t *testing.T) {
		s := setup(t)
		s.SetStatus(ctx, "ord_1", order.Paid)
		if got := collect(t, s, errors.New("mail server down")); len(got) != 1 {
			t.Fatalf("first try saw %d messages", len(got))
		}
		if got := collect(t, s, nil); len(got) != 1 {
			t.Errorf("after a failure, the message must come back: got %d", len(got))
		}
	})

	t.Run("CancelledQueuesNothing", func(t *testing.T) {
		s := setup(t)
		s.SetStatus(ctx, "ord_1", order.Cancelled)
		if got := collect(t, s, nil); len(got) != 0 {
			t.Errorf("cancelled order queued %+v", got)
		}
	})
}
