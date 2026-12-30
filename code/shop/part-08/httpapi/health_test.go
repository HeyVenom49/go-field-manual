package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadyzFailsWhenDraining(t *testing.T) {
	h := &Health{}
	get := func() int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/readyz", nil))
		return w.Code
	}
	if got := get(); got != http.StatusOK {
		t.Fatalf("ready = %d, want 200", got)
	}
	h.Drain() // shutdown has started: the load balancer must stop sending traffic
	if got := get(); got != http.StatusServiceUnavailable {
		t.Errorf("draining = %d, want 503", got)
	}
}

func TestReadyzChecksDatabase(t *testing.T) {
	h := &Health{Ping: func(context.Context) error { return errors.New("connection refused") }}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/readyz", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("database down = %d, want 503", w.Code)
	}
}
