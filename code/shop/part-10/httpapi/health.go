package httpapi

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"
)

// Health answers GET /readyz: "send me traffic?" It's different from
// /healthz ("am I alive?"): a shop that's shutting down, or has lost its
// database, is alive but not ready.
type Health struct {
	// Ping checks the database, if there is one.
	Ping func(ctx context.Context) error

	draining atomic.Bool // set from the shutdown goroutine, read by every request
}

// Drain marks the shop as shutting down: /readyz fails from now on, so
// the load balancer stops sending new requests here.
func (h *Health) Drain() { h.draining.Store(true) }

func (h *Health) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.draining.Load() {
		writeProblem(w, http.StatusServiceUnavailable, "shutting down")
		return
	}
	if h.Ping != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := h.Ping(ctx); err != nil {
			writeProblem(w, http.StatusServiceUnavailable, "database unreachable")
			return
		}
	}
	w.Write([]byte("ready\n"))
}
