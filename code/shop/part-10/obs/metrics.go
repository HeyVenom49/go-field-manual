// Package obs holds the shop's Prometheus metrics. A nil *Metrics means
// "no metrics": every method does nothing, so tests and tools can skip them.
package obs

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics is everything the shop measures.
type Metrics struct {
	// Registry holds only the shop's metrics plus the Go runtime's, not
	// whatever some library registered globally.
	Registry *prometheus.Registry
	Requests *prometheus.CounterVec   // dukaan_http_requests_total{route,method,code}
	Duration *prometheus.HistogramVec // dukaan_http_request_duration_seconds{route}
	Orders   *prometheus.CounterVec   // dukaan_orders_total{status}
}

func New() *Metrics {
	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	f := promauto.With(reg)
	return &Metrics{
		Registry: reg,
		Requests: f.NewCounterVec(prometheus.CounterOpts{
			Name: "dukaan_http_requests_total",
			Help: "HTTP requests, by route pattern, method and status code.",
		}, []string{"route", "method", "code"}),
		Duration: f.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "dukaan_http_request_duration_seconds",
			Help:    "How long HTTP requests took, by route pattern.",
			Buckets: prometheus.DefBuckets, // 5ms … 10s
		}, []string{"route"}),
		Orders: f.NewCounterVec(prometheus.CounterOpts{
			Name: "dukaan_orders_total",
			Help: "Order attempts, by outcome: paid, out_of_stock, payment_failed or rejected.",
		}, []string{"status"}),
	}
}

// Handler serves the metrics in Prometheus's text format, for /metrics.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{})
}

// ObserveRequest records one finished request. route must be a pattern
// like "/v1/products/{sku}", never the real path: every distinct label
// value is a new time series, and real paths never stop growing.
func (m *Metrics) ObserveRequest(route, method string, code int, d time.Duration) {
	if m == nil {
		return
	}
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
	default:
		method = "other" // clients can send any method name; don't let them add series
	}
	m.Requests.WithLabelValues(route, method, strconv.Itoa(code)).Inc()
	m.Duration.WithLabelValues(route).Observe(d.Seconds())
}

// OrderPlaced counts one order attempt by its outcome.
func (m *Metrics) OrderPlaced(status string) {
	if m == nil {
		return
	}
	m.Orders.WithLabelValues(status).Inc()
}

// WatchOutbox adds dukaan_outbox_pending, which calls pending each time
// Prometheus scrapes. A growing number means receipts aren't going out.
func (m *Metrics) WatchOutbox(pending func(context.Context) (int, error)) {
	m.Registry.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "dukaan_outbox_pending",
		Help: "Receipts waiting to be sent.",
	}, func() float64 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		n, err := pending(ctx)
		if err != nil {
			return math.NaN() // "unknown", which alerts can tell apart from 0
		}
		return float64(n)
	}))
}
