// Structured logging with log/slog: levels, JSON output, attributes, child
// loggers, request-scoped values from the context, and redaction.
package main

import (
	"context"
	"log/slog"
	"os"
)

type ctxKey struct{}

// ContextHandler adds the request ID stored in the context to every record.
type ContextHandler struct{ slog.Handler }

func (h ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(ctxKey{}).(string); ok {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

func (h ContextHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return ContextHandler{h.Handler.WithAttrs(as)}
}
func (h ContextHandler) WithGroup(name string) slog.Handler {
	return ContextHandler{h.Handler.WithGroup(name)}
}

type User struct {
	ID       string
	Email    string
	Password string
}

// LogValue controls how a User appears in logs: never the password, and
// only part of the email (personal data).
func (u User) LogValue() slog.Value {
	return slog.GroupValue(slog.String("id", u.ID), slog.String("email_domain", domain(u.Email)))
}

func domain(email string) string {
	for i := range email {
		if email[i] == '@' {
			return email[i+1:]
		}
	}
	return ""
}

func main() {
	level := new(slog.LevelVar) // can be changed at runtime, e.g. from an admin endpoint
	level.Set(slog.LevelInfo)

	base := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{} // dropped so this demo's output is stable
			}
			return a
		},
	})
	log := slog.New(ContextHandler{base}).With("service", "orders", "version", "1.8.2")

	log.Info("server starting", "addr", ":8080")
	log.Debug("not shown: level is info")

	ctx := context.WithValue(context.Background(), ctxKey{}, "req-7f3a")
	log.InfoContext(ctx, "order created",
		"order_id", "A1", "total_paise", 149900,
		slog.Group("customer", "tier", "gold", "country", "IN"))

	u := User{ID: "u_42", Email: "asha@example.com", Password: "hunter2"}
	log.WarnContext(ctx, "payment retry", "user", u, "attempt", 2)

	level.Set(slog.LevelDebug) // turn on debug logs without a restart
	log.Debug("cache miss", "key", "product:42")

	payments := log.WithGroup("payment") // child logger: every attr nested under "payment"
	payments.ErrorContext(ctx, "gateway timeout", "provider", "card-gateway", "timeout_ms", 3000)

	quiet := slog.New(slog.DiscardHandler) // Go 1.24+: a logger that drops everything (tests)
	quiet.Error("never printed")
}
