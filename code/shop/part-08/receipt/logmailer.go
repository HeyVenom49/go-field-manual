package receipt

import (
	"context"
	"log/slog"
)

// LogMailer "sends" email by logging it. The shop uses it until a real
// email provider is set up; it implements Mailer like a real one would.
type LogMailer struct{ Log *slog.Logger }

func (m LogMailer) Send(ctx context.Context, to, subject, body string) error {
	m.Log.InfoContext(ctx, "email", "to", to, "subject", subject)
	return nil
}
