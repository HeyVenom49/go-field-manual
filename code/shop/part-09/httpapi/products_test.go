package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestHealthz(t *testing.T) {
	w := newShop(t).do(t, "GET", "/healthz", "")
	if w.Code != http.StatusOK || w.Body.String() != "ok\n" {
		t.Errorf("GET /healthz = %d %q, want 200 \"ok\\n\"", w.Code, w.Body)
	}
}

func TestGetProduct(t *testing.T) {
	w := newShop(t).do(t, "GET", "/v1/products/JAR-03", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	// Prices travel as whole paise (no float rounding), plus text for display.
	if got["sku"] != "JAR-03" || got["price"] != 1250.0 || got["price_display"] != "₹12.50" || got["stock"] != 9.0 {
		t.Errorf("body = %v", got)
	}
}

func TestGetProductMissing(t *testing.T) {
	w := newShop(t).do(t, "GET", "/v1/products/NOPE-1", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
	var p map[string]any
	json.Unmarshal(w.Body.Bytes(), &p)
	if p["status"] != 404.0 || p["title"] != "Not Found" || p["type"] != "about:blank" || p["detail"] == "" {
		t.Errorf("problem = %v", p)
	}
}
