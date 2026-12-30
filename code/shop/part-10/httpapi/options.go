package httpapi

import (
	"log/slog"

	"github.com/you/dukaan/obs"
)

// An Option changes one setting of New. Options make New easy to call
// (most callers need none) and easy to grow: adding a setting adds an
// option, and no existing call has to change.
type Option func(*api)

// WithLogger sets where the API logs. The default is slog.Default().
func WithLogger(log *slog.Logger) Option {
	return func(a *api) { a.log = log }
}

// WithLoginLimit sets how many login tries each IP address gets a minute.
// The default is 5; 0 turns the limit off.
func WithLoginLimit(perMinute int) Option {
	return func(a *api) { a.loginLimit = perMinute }
}

// WithMetrics records Prometheus metrics (Topic 47). The default is none.
func WithMetrics(m *obs.Metrics) Option {
	return func(a *api) { a.metrics = m }
}
