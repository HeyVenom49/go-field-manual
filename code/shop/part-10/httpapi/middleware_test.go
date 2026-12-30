package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/you/dukaan/checkout"
)

func TestRequestIDEchoed(t *testing.T) {
	s := newShop(t)
	if got := s.do(t, "GET", "/healthz", "", "X-Request-ID", "abc-123").Header().Get("X-Request-ID"); got != "abc-123" {
		t.Errorf("X-Request-ID = %q, want the caller's abc-123", got)
	}
	if got := s.do(t, "GET", "/healthz", "").Header().Get("X-Request-ID"); len(got) != 16 {
		t.Errorf("X-Request-ID = %q, want a new 16-character ID", got)
	}
	// A caller can't put anything they like into our logs.
	if got := s.do(t, "GET", "/healthz", "", "X-Request-ID", "bad id\nINFO fake").Header().Get("X-Request-ID"); strings.ContainsAny(got, " \n") {
		t.Errorf("X-Request-ID = %q: unsafe value was kept", got)
	}
}

func TestRecoverReturns500(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, nil))
	h := recoverer(log, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		var m map[string]int
		m["x"] = 1 // panics
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/boom", nil))
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "nil map") {
		t.Errorf("status = %d body %q: want 500 without the panic's details", w.Code, w.Body)
	}
	if !strings.Contains(logs.String(), "nil map") || !strings.Contains(logs.String(), `"stack"`) {
		t.Errorf("log should record the panic and its stack: %s", logs.String())
	}
}

func TestAccessLogHasStatus(t *testing.T) {
	s := newShop(t)
	var logs bytes.Buffer
	svc := &checkout.Service{Store: s.store, Payments: s.pay}
	s.h = New(svc, s.store, WithLogger(slog.New(slog.NewJSONHandler(&logs, nil))))
	s.do(t, "GET", "/v1/products/NOPE-1", "", "X-Request-ID", "req-7")
	line := logs.String()
	for _, want := range []string{`"msg":"request"`, `"method":"GET"`, `"path":"/v1/products/NOPE-1"`, `"status":404`, `"request_id":"req-7"`} {
		if !strings.Contains(line, want) {
			t.Errorf("access log %s is missing %s", line, want)
		}
	}
}
