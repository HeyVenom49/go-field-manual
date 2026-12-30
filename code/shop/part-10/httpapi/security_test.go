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

func TestSecurityHeaders(t *testing.T) {
	w := newShop(t).do(t, "GET", "/v1/products/TEA-01", "")
	for name, want := range map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"Referrer-Policy":           "no-referrer",
		"Content-Security-Policy":   "default-src 'none'; frame-ancestors 'none'",
		"Strict-Transport-Security": "max-age=63072000; includeSubDomains",
		"Cache-Control":             "no-store",
	} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestCrossSiteBlocked(t *testing.T) {
	s := newShop(t)
	// A browser on another site submitting a form to the shop, with the
	// customer's cookie attached: classic CSRF.
	w := s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":1}]}`, "Sec-Fetch-Site", "cross-site")
	if w.Code != http.StatusForbidden {
		t.Errorf("cross-site POST = %d, want 403", w.Code)
	}
	if w := s.do(t, "GET", "/v1/products/TEA-01", "", "Sec-Fetch-Site", "cross-site"); w.Code != http.StatusOK {
		t.Errorf("cross-site GET = %d, want 200 (reading is safe)", w.Code)
	}
}

func TestLoginRateLimited(t *testing.T) {
	s := newShop(t) // newShop logged in once already: 1 of the 5
	s.cookie = nil
	body := `{"email":"test@example.com","password":"wrong password"}`
	for i := range 4 {
		if w := s.do(t, "POST", "/v1/login", body); w.Code != http.StatusUnauthorized {
			t.Fatalf("try %d = %d, want 401", i+2, w.Code)
		}
	}
	w := s.do(t, "POST", "/v1/login", body)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("6th try = %d (Retry-After %q), want 429 with Retry-After", w.Code, w.Header().Get("Retry-After"))
	}
	// Someone else, on another IP address, isn't affected.
	req := httptest.NewRequest("POST", "/v1/login", strings.NewReader(body))
	req.RemoteAddr = "198.51.100.7:5555"
	other := httptest.NewRecorder()
	s.h.ServeHTTP(other, req)
	if other.Code != http.StatusUnauthorized {
		t.Errorf("another IP = %d, want 401", other.Code)
	}
}

func TestLogsRedactSecrets(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{ReplaceAttr: RedactSecrets}))
	log.Info("debugging", "password", "hunter2hunter2", "token", "abc123", "Cookie", "dukaan_session=xyz", "user", "asha")
	if out := logs.String(); strings.Contains(out, "hunter2") || strings.Contains(out, "abc123") || strings.Contains(out, "xyz") || !strings.Contains(out, "asha") {
		t.Errorf("log = %s: secrets must be [redacted], other fields kept", out)
	}

	// A whole signup and login through the API leaves no password or token in the log.
	logs.Reset()
	s := newShop(t)
	svc := &checkout.Service{Store: s.store, Payments: s.pay}
	s.h = New(svc, s.store, WithLogger(log))
	c := s.login(t, "ravi@example.com", "ravi's secret pw")
	if out := logs.String(); strings.Contains(out, "ravi's secret pw") || strings.Contains(out, c.Value) {
		t.Errorf("the log holds a password or session token:\n%s", out)
	}
}
