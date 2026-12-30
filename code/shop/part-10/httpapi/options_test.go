package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/payment"
)

// logins sends n wrong-password logins from one address and returns the
// last status code.
func logins(h http.Handler, n int) int {
	code := 0
	for range n {
		req := httptest.NewRequest("POST", "/v1/login", strings.NewReader(`{"email":"x@example.com","password":"not the password"}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		code = w.Code
	}
	return code
}

func TestOptionsDefaults(t *testing.T) {
	var logs bytes.Buffer // catch the default logger's lines instead of printing them
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	store := memstore.New(catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 25000, Stock: 5})
	h := New(&checkout.Service{Store: store, Payments: &payment.Fake{}}, store) // no options at all
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/products/TEA-01", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET with no options = %d, want 200", w.Code)
	}
	if code := logins(h, 5); code != http.StatusUnauthorized {
		t.Errorf("5th login = %d, want 401: the default allows 5 a minute", code)
	}
	if code := logins(h, 1); code != http.StatusTooManyRequests {
		t.Errorf("6th login = %d, want 429", code)
	}
	if !strings.Contains(logs.String(), "path=/v1/products/TEA-01") {
		t.Errorf("no access log in slog.Default(); got:\n%s", logs.String())
	}
}

func TestWithLoginLimit(t *testing.T) {
	store := memstore.New()
	svc := &checkout.Service{Store: store, Payments: &payment.Fake{}}
	quiet := WithLogger(slog.New(slog.DiscardHandler))

	h := New(svc, store, quiet, WithLoginLimit(2))
	if code := logins(h, 2); code != http.StatusUnauthorized {
		t.Errorf("2nd login = %d, want 401", code)
	}
	if code := logins(h, 1); code != http.StatusTooManyRequests {
		t.Errorf("3rd login with a limit of 2 = %d, want 429", code)
	}

	h = New(svc, store, quiet, WithLoginLimit(0)) // 0 turns the limit off (for load tests, say)
	if code := logins(h, 20); code != http.StatusUnauthorized {
		t.Errorf("20th login with no limit = %d, want 401", code)
	}
}
