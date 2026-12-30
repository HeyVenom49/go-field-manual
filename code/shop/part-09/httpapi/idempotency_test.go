package httpapi

import (
	"net/http"
	"testing"
)

func TestOrderNeedsIdempotencyKey(t *testing.T) {
	s := newShop(t)
	if w := s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":1}]}`, "Idempotency-Key", ""); w.Code != http.StatusBadRequest {
		t.Errorf("no key = %d, want 400", w.Code)
	}
}

func TestIdempotencyKeyOverHTTP(t *testing.T) {
	s := newShop(t)
	body := `{"lines":[{"sku":"TEA-01","qty":1}]}`
	a := s.do(t, "POST", "/v1/orders", body, "Idempotency-Key", "tap-1")
	b := s.do(t, "POST", "/v1/orders", body, "Idempotency-Key", "tap-1")
	if a.Code != http.StatusCreated || b.Code != http.StatusCreated || a.Header().Get("Location") != b.Header().Get("Location") {
		t.Errorf("same key twice: %d %s / %d %s; want the same order", a.Code, a.Header().Get("Location"), b.Code, b.Header().Get("Location"))
	}
	if w := s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":2}]}`, "Idempotency-Key", "tap-1"); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("same key, different cart = %d, want 422", w.Code)
	}
}
