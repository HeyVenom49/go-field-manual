// Distributed tracing by hand: three HTTP services pass a W3C traceparent
// header, each records spans with its parent's ID, and the spans rebuild the
// request's path and timing. OpenTelemetry does exactly this for you (see
// the ext example). A fake clock and seeded IDs keep the output fixed.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

type Span struct {
	TraceID, SpanID, ParentID string
	Service, Name             string
	Start, End                time.Time
}

// Tracer records finished spans. One shared recorder stands in for the
// collector that real services export to.
type Tracer struct {
	mu    sync.Mutex
	spans []Span
	rng   *rand.Rand
	clock time.Time
}

func (t *Tracer) now() time.Time       { t.mu.Lock(); defer t.mu.Unlock(); return t.clock }
func (t *Tracer) work(d time.Duration) { t.mu.Lock(); t.clock = t.clock.Add(d); t.mu.Unlock() }
func (t *Tracer) id(n int) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	var b strings.Builder
	for range n {
		fmt.Fprintf(&b, "%02x", t.rng.UintN(256))
	}
	return b.String()
}

type ctxKey struct{}

// Start begins a span as a child of the span in ctx (or a new trace).
func (t *Tracer) Start(ctx context.Context, service, name string) (context.Context, *Span) {
	s := &Span{SpanID: t.id(8), Service: service, Name: name, Start: t.now()}
	if parent, ok := ctx.Value(ctxKey{}).(*Span); ok {
		s.TraceID, s.ParentID = parent.TraceID, parent.SpanID
	} else {
		s.TraceID = t.id(16)
	}
	return context.WithValue(ctx, ctxKey{}, s), s
}

func (t *Tracer) End(s *Span) {
	s.End = t.now()
	t.mu.Lock()
	t.spans = append(t.spans, *s)
	t.mu.Unlock()
}

// Inject writes traceparent: version-traceid-parentid-flags (01 = sampled).
func Inject(ctx context.Context, h http.Header) {
	if s, ok := ctx.Value(ctxKey{}).(*Span); ok {
		h.Set("traceparent", "00-"+s.TraceID+"-"+s.SpanID+"-01")
	}
}

// Extract turns an incoming traceparent into a remote parent span.
func Extract(ctx context.Context, h http.Header) context.Context {
	p := strings.Split(h.Get("traceparent"), "-")
	if len(p) != 4 || p[0] != "00" || len(p[1]) != 32 || len(p[2]) != 16 {
		return ctx // missing or malformed: start a new trace
	}
	return context.WithValue(ctx, ctxKey{}, &Span{TraceID: p[1], SpanID: p[2]})
}

// Middleware: one server span per request, joined to the caller's trace.
func (t *Tracer) Middleware(service string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := t.Start(Extract(r.Context(), r.Header), service, r.Method+" "+r.URL.Path)
		defer t.End(span)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// call makes an outgoing request that carries the trace.
func call(ctx context.Context, method, url string) {
	req, _ := http.NewRequestWithContext(ctx, method, url, nil)
	Inject(ctx, req.Header)
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

// logger adds trace_id to every log line, so logs and traces link up.
func logWith(ctx context.Context, log *slog.Logger) *slog.Logger {
	if s, ok := ctx.Value(ctxKey{}).(*Span); ok {
		return log.With("trace_id", s.TraceID[:8]+"…", "span_id", s.SpanID)
	}
	return log
}

func main() {
	tr := &Tracer{rng: rand.New(rand.NewPCG(7, 7)), clock: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	noTime := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: noTime}))

	inventory := httptest.NewServer(tr.Middleware("inventory", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tr.work(1900 * time.Millisecond) // a missing index: the slow part
		logWith(r.Context(), log).Warn("slow stock query", "sku", "KETTLE-1")
	})))
	defer inventory.Close()

	orders := httptest.NewServer(tr.Middleware("orders", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tr.work(5 * time.Millisecond)
		_, db := tr.Start(r.Context(), "orders", "db INSERT orders")
		tr.work(30 * time.Millisecond)
		tr.End(db)
		call(r.Context(), "POST", inventory.URL+"/reserve") // sibling of the db span
		tr.work(5 * time.Millisecond)
	})))
	defer orders.Close()

	gateway := httptest.NewServer(tr.Middleware("gateway", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tr.work(10 * time.Millisecond) // auth, rate limit
		call(r.Context(), "POST", orders.URL+"/orders")
		logWith(r.Context(), log).Info("checkout done")
	})))
	defer gateway.Close()

	call(context.Background(), "POST", gateway.URL+"/checkout")

	// Rebuild the trace as a waterfall, the way Jaeger or Tempo show it.
	spans := slices.SortedFunc(slices.Values(tr.spans), func(a, b Span) int { return a.Start.Compare(b.Start) })
	root := spans[0]
	depth := map[string]int{root.SpanID: 0}
	fmt.Printf("\ntrace %s…: %d spans across 3 services, all sharing one trace ID\n", root.TraceID[:8], len(spans))
	for _, s := range spans {
		if s.SpanID != root.SpanID {
			depth[s.SpanID] = depth[s.ParentID] + 1
		}
		d := s.End.Sub(s.Start)
		bar := strings.Repeat(" ", int(s.Start.Sub(root.Start)/(100*time.Millisecond))) + strings.Repeat("█", max(1, int(d/(100*time.Millisecond))))
		fmt.Printf("%-36s %6dms  %s\n", strings.Repeat("  ", depth[s.SpanID])+s.Service+": "+s.Name, d.Milliseconds(), bar)
	}
	slowest := slices.MaxFunc(spans[1:], func(a, b Span) int {
		return int(a.End.Sub(a.Start)-a.childTime(spans)) - int(b.End.Sub(b.Start)-b.childTime(spans))
	})
	fmt.Printf("most self time: %s %s\n", slowest.Service, slowest.Name)
}

// childTime is how much of a span was spent in its direct children.
func (s Span) childTime(all []Span) time.Duration {
	var d time.Duration
	for _, c := range all {
		if c.ParentID == s.SpanID {
			d += c.End.Sub(c.Start)
		}
	}
	return d
}
