// RED metrics (Rate, Errors, Duration) as Prometheus-format text, written
// with only the standard library so you can see exactly what a scrape
// returns. Real services use github.com/prometheus/client_golang (see the
// ext example); the output format is the same.
package main

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

var buckets = []float64{0.05, 0.1, 0.25, 0.5, 1} // seconds; +Inf is implicit

type series struct {
	count   int
	sum     float64
	buckets []int // cumulative counts per bucket
}

type Metrics struct {
	mu       sync.Mutex
	requests map[string]int     // key: method|route|status
	latency  map[string]*series // key: route
	now      func() time.Time
}

// statusWriter remembers the status code the handler wrote.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

// Middleware records every request. The route label is the mux pattern
// (Request.Pattern, Go 1.23), never the raw path: /links/abc and /links/xyz
// must be ONE series, or the number of time series explodes.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := m.now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		secs := m.now().Sub(start).Seconds()

		m.mu.Lock()
		defer m.mu.Unlock()
		m.requests[fmt.Sprintf("%s|%s|%d", r.Method, route, sw.status)]++
		s := m.latency[route]
		if s == nil {
			s = &series{buckets: make([]int, len(buckets))}
			m.latency[route] = s
		}
		s.count++
		s.sum += secs
		for i, le := range buckets {
			if secs <= le {
				s.buckets[i]++
			}
		}
	})
}

// ServeHTTP renders the Prometheus text exposition format.
func (m *Metrics) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintln(w, "# HELP http_requests_total Requests by method, route and status.")
	fmt.Fprintln(w, "# TYPE http_requests_total counter")
	for _, k := range slices.Sorted(maps.Keys(m.requests)) {
		p := strings.Split(k, "|")
		fmt.Fprintf(w, "http_requests_total{method=%q,route=%q,status=%q} %d\n", p[0], p[1], p[2], m.requests[k])
	}
	fmt.Fprintln(w, "# HELP http_request_duration_seconds Request latency.")
	fmt.Fprintln(w, "# TYPE http_request_duration_seconds histogram")
	for _, route := range slices.Sorted(maps.Keys(m.latency)) {
		s := m.latency[route]
		for i, le := range buckets {
			fmt.Fprintf(w, "http_request_duration_seconds_bucket{route=%q,le=\"%g\"} %d\n", route, le, s.buckets[i])
		}
		fmt.Fprintf(w, "http_request_duration_seconds_bucket{route=%q,le=\"+Inf\"} %d\n", route, s.count)
		fmt.Fprintf(w, "http_request_duration_seconds_sum{route=%q} %g\n", route, s.sum)
		fmt.Fprintf(w, "http_request_duration_seconds_count{route=%q} %d\n", route, s.count)
	}
}

func main() {
	// A fake clock: each handler "takes" a chosen time, so the output is fixed.
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m := &Metrics{requests: map[string]int{}, latency: map[string]*series{}, now: func() time.Time { return clock }}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/links/{code}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("code") == "missing" {
			clock = clock.Add(20 * time.Millisecond)
			http.NotFound(w, r)
			return
		}
		clock = clock.Add(80 * time.Millisecond)
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("POST /api/links", func(w http.ResponseWriter, r *http.Request) {
		clock = clock.Add(400 * time.Millisecond) // slow: writes to the database
		w.WriteHeader(http.StatusCreated)
	})
	app := m.Middleware(mux)

	for _, req := range []struct{ method, path string }{
		{"GET", "/api/links/abc"}, {"GET", "/api/links/xyz"}, {"GET", "/api/links/missing"},
		{"POST", "/api/links"}, {"GET", "/api/links/q1w2e3"},
	} {
		app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(req.method, req.path, nil))
	}

	// What Prometheus sees when it scrapes /metrics:
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	io.Copy(os.Stdout, rec.Body)
}
