package receipt

import (
	"context"

	"github.com/you/dukaan/order"
)

// Mailer sends one email. The real one talks to an email provider;
// tests use fakemail.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// Job is one receipt to send.
type Job struct {
	To    string
	Order order.Order
}

// Subject is the email's subject line.
func (j Job) Subject() string { return "Your dukaan order " + j.Order.ID }

// Body is the receipt itself.
func (j Job) Body() string { return Render(j.Order) }
