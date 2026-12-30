package receipt

import (
	"context"
	"log/slog"
	"time"

	"github.com/you/dukaan/internal/safe"
	"github.com/you/dukaan/order"
)

// Message is one "order.paid" event waiting in the outbox.
type Message struct {
	ID      int64
	OrderID string
	To      string // the customer's email; "" if they have no account
}

// Outbox is where the store keeps events written in the same transaction
// as the order change. If the order is saved, so is its event, and if a
// crash loses one, it loses both. There's no "paid but no receipt".
type Outbox interface {
	// ProcessOutbox hands up to limit unsent messages to fn, one at a
	// time. A message is marked sent only if fn returns nil; otherwise
	// it comes round again later. It returns how many were marked sent.
	ProcessOutbox(ctx context.Context, limit int, fn func(context.Context, Message) error) (int, error)
}

// OnceMailer is a mailer that sends each key at most once, like an email
// provider's idempotency key. The outbox delivers "at least once": after
// a crash a message comes again, and the key stops a second email.
type OnceMailer interface {
	SendOnce(ctx context.Context, key, to, subject, body string) error
}

// OrderGetter reads an order, to render its receipt.
type OrderGetter interface {
	GetOrder(ctx context.Context, id string) (order.Order, error)
}

// Worker sends the receipts waiting in the outbox.
type Worker struct {
	Outbox Outbox
	Orders OrderGetter
	Mailer Mailer
	Log    *slog.Logger
	Every  time.Duration // how often to look; zero means 2s
}

// Once handles one batch and returns how many receipts went out.
func (w *Worker) Once(ctx context.Context) (int, error) {
	return w.Outbox.ProcessOutbox(ctx, 20, func(ctx context.Context, m Message) error {
		if m.To == "" {
			return nil // nobody to email: done
		}
		o, err := w.Orders.GetOrder(ctx, m.OrderID)
		if err != nil {
			return err
		}
		j := Job{To: m.To, Order: o}
		if om, ok := w.Mailer.(OnceMailer); ok {
			return om.SendOnce(ctx, "receipt:"+o.ID, j.To, j.Subject(), j.Body())
		}
		return w.Mailer.Send(ctx, j.To, j.Subject(), j.Body())
	})
}

// Run calls Once every few seconds until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	every := w.Every
	if every <= 0 {
		every = 2 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		err := safe.Do(func() error { // a panic in one batch can't stop receipts for good
			_, err := w.Once(ctx)
			return err
		})
		if err != nil && ctx.Err() == nil {
			w.Log.Error("outbox", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
