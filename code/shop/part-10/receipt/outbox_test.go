package receipt_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/you/dukaan/auth"
	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/receipt"
	"github.com/you/dukaan/receipt/fakemail"
)

// crashAfterSend sends the email, then fails as if the worker died
// before it could mark the message as sent.
type crashAfterSend struct{ *fakemail.Mailer }

func (c crashAfterSend) SendOnce(ctx context.Context, key, to, subject, body string) error {
	c.Mailer.SendOnce(ctx, key, to, subject, body)
	return errors.New("worker crashed")
}

func TestOutboxSendsOnce(t *testing.T) {
	ctx := context.Background()
	store := memstore.New(catalog.Product{SKU: "TEA-01", Price: 25000, Stock: 5})
	store.CreateUser(ctx, auth.User{ID: "cust_1", Email: "asha@example.com", PasswordHash: "x"})
	o := order.Order{ID: "ord_1", CustomerID: "cust_1", Status: order.Pending, Lines: []order.Line{{SKU: "TEA-01", Qty: 2, Price: 25000}}}
	o.Total = o.Sum()
	store.PlaceOrder(ctx, o)
	store.SetStatus(ctx, "ord_1", order.Paid)

	mail := &fakemail.Mailer{}
	log := slog.New(slog.DiscardHandler)
	crashy := &receipt.Worker{Outbox: store, Orders: store, Mailer: crashAfterSend{mail}, Log: log}
	if n, _ := crashy.Once(ctx); n != 0 {
		t.Fatalf("crashed worker marked %d as sent", n)
	}
	// A new worker starts: the message is delivered again ("at least once")...
	w := &receipt.Worker{Outbox: store, Orders: store, Mailer: mail, Log: log}
	if n, err := w.Once(ctx); n != 1 || err != nil {
		t.Fatalf("redelivery: sent %d, err %v", n, err)
	}
	// ...but the mailer remembers the order ID, so the customer gets one email.
	sent := mail.Sent()
	if len(sent) != 1 || sent[0].To != "asha@example.com" || sent[0].Subject != "Your dukaan order ord_1" {
		t.Fatalf("sent = %+v, want exactly one receipt to asha", sent)
	}
	if n, _ := w.Once(ctx); n != 0 {
		t.Errorf("a sent message was processed again (%d)", n)
	}
}
