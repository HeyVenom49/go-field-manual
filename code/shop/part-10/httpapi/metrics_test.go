package httpapi

import (
	"log/slog"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/obs"
)

func TestMetricsCountRequests(t *testing.T) {
	s := newShop(t)
	m := obs.New()
	svc := &checkout.Service{Store: s.store, Payments: s.pay, Keys: s.store}
	s.h = New(svc, s.store, WithLogger(slog.New(slog.DiscardHandler)), WithMetrics(m))

	s.do(t, "GET", "/v1/products/TEA-01", "")
	s.do(t, "GET", "/v1/products/MUG-02", "")
	s.do(t, "GET", "/v1/products/NOPE-99", "")
	s.do(t, "GET", "/no/such/page", "")
	s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":1}]}`)
	s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"MUG-02","qty":5}]}`) // only 1 mug

	for _, c := range []struct {
		route, method, code string
		want                float64
	}{
		// The label is the route pattern, never the real path: two SKUs, one series.
		{"/v1/products/{sku}", "GET", "200", 2},
		{"/v1/products/{sku}", "GET", "404", 1},
		{"unmatched", "GET", "404", 1},
		{"/v1/orders", "POST", "201", 1},
		{"/v1/orders", "POST", "409", 1},
	} {
		if got := testutil.ToFloat64(m.Requests.WithLabelValues(c.route, c.method, c.code)); got != c.want {
			t.Errorf("requests{%s %s %s} = %v, want %v", c.route, c.method, c.code, got, c.want)
		}
	}
	if n := testutil.CollectAndCount(m.Requests); n != 5 {
		t.Errorf("%d request series, want 5 (a series per real path would grow forever)", n)
	}
	if got := testutil.ToFloat64(m.Orders.WithLabelValues("paid")); got != 1 {
		t.Errorf("orders{paid} = %v, want 1", got)
	}
	if got := testutil.ToFloat64(m.Orders.WithLabelValues("out_of_stock")); got != 1 {
		t.Errorf("orders{out_of_stock} = %v, want 1", got)
	}
}
