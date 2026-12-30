package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/you/dukaan/checkout"
)

// measure records every request in the metrics. It must wrap the mux
// directly: the mux writes the matched pattern into r.Pattern (Go 1.23+),
// and a layer that copies the request (r.WithContext) never sees it.
func (a *api) measure(next http.Handler) http.Handler {
	if a.metrics == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		// "GET /v1/products/{sku}" → "/v1/products/{sku}"; no match (404) → "unmatched".
		route := "unmatched"
		if r.Pattern != "" {
			_, route, _ = strings.Cut(r.Pattern, " ")
		}
		a.metrics.ObserveRequest(route, r.Method, status, time.Since(start))
	})
}

// orderOutcome names a failed checkout for dukaan_orders_total.
func orderOutcome(err error) string {
	var oos *checkout.OutOfStockError
	switch {
	case errors.As(err, &oos):
		return "out_of_stock"
	case errors.Is(err, checkout.ErrPayment):
		return "payment_failed"
	default:
		return "rejected"
	}
}
