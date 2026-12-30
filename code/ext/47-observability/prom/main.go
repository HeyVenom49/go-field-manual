// The same RED metrics with the official Prometheus client library.
package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type metrics struct {
	requests *prometheus.CounterVec
	latency  *prometheus.HistogramVec
	inflight prometheus.Gauge
}

func newMetrics(reg prometheus.Registerer) *metrics {
	m := &metrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total", Help: "Requests by method, route and status.",
		}, []string{"method", "route", "status"}),
		latency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "http_request_duration_seconds", Help: "Request latency.",
			Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1},
		}, []string{"route"}),
		inflight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_requests_in_flight", Help: "Requests being served now.",
		}),
	}
	reg.MustRegister(m.requests, m.latency, m.inflight)
	return m
}

func main() {
	// A private registry: only our metrics (the default one also adds
	// go_* and process_* runtime metrics, which you'd normally keep).
	reg := prometheus.NewRegistry()
	m := newMetrics(reg)

	// In a real middleware these come from the request (Topic 36). Fixed
	// durations keep this demo's output the same on every run.
	observe := func(method, route string, status int, d time.Duration) {
		m.requests.WithLabelValues(method, route, fmt.Sprint(status)).Inc()
		m.latency.WithLabelValues(route).Observe(d.Seconds())
	}
	observe("GET", "/api/links/{code}", 200, 80*time.Millisecond)
	observe("GET", "/api/links/{code}", 200, 80*time.Millisecond)
	observe("GET", "/api/links/{code}", 404, 20*time.Millisecond)
	observe("POST", "/api/links", 201, 400*time.Millisecond)
	m.inflight.Set(2)

	srv := httptest.NewServer(promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		// Show the counter, the gauge, and the POST route's histogram.
		if strings.HasPrefix(line, "http_requests_total") || strings.HasPrefix(line, "http_requests_in_flight ") ||
			strings.Contains(line, `route="/api/links"`) {
			fmt.Println(line)
		}
	}
}
