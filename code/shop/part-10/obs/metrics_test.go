package obs

import (
	"context"
	"errors"
	"math"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestObserveRequest(t *testing.T) {
	m := New()
	m.ObserveRequest("/v1/products/{sku}", "GET", 200, 0)
	m.ObserveRequest("/v1/products/{sku}", "GET", 200, 0)
	m.ObserveRequest("/v1/products/{sku}", "BREW", 405, 0)
	if n := testutil.ToFloat64(m.Requests.WithLabelValues("/v1/products/{sku}", "GET", "200")); n != 2 {
		t.Errorf("GET 200 count = %v, want 2", n)
	}
	// Methods a client makes up are one label value, not one per invention.
	if n := testutil.ToFloat64(m.Requests.WithLabelValues("/v1/products/{sku}", "other", "405")); n != 1 {
		t.Errorf("made-up method count = %v, want 1 under \"other\"", n)
	}
	var nilMetrics *Metrics
	nilMetrics.ObserveRequest("/x", "GET", 200, 0) // nil means "no metrics": no panic
	nilMetrics.OrderPlaced("paid")
}

func TestOutboxPendingGauge(t *testing.T) {
	m := New()
	n, err := 3, error(nil)
	m.WatchOutbox(func(context.Context) (int, error) { return n, err })
	if got := gauge(t, m, "dukaan_outbox_pending"); got != 3 {
		t.Errorf("pending = %v, want 3", got)
	}
	err = errors.New("database down")
	if got := gauge(t, m, "dukaan_outbox_pending"); !math.IsNaN(got) {
		t.Errorf("pending when the count fails = %v, want NaN (unknown, not 0)", got)
	}
}

func TestHandlerServesText(t *testing.T) {
	m := New()
	m.OrderPlaced("paid")
	w := httptest.NewRecorder()
	m.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	body := w.Body.String()
	for _, want := range []string{`dukaan_orders_total{status="paid"} 1`, "go_goroutines", "# HELP dukaan_orders_total"} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics is missing %q", want)
		}
	}
}

// gauge reads one gauge's current value from the registry.
func gauge(t *testing.T, m *Metrics, name string) float64 {
	t.Helper()
	families, err := m.Registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		if f.GetName() == name {
			return f.GetMetric()[0].GetGauge().GetValue()
		}
	}
	t.Fatalf("no metric %s", name)
	return 0
}
