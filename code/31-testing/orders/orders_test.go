package orders

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// fakeStore is a fake: a tiny working implementation, not a script of expected calls.
type fakeStore map[string]Order

func (f fakeStore) Order(_ context.Context, id string) (Order, error) {
	if o, ok := f[id]; ok {
		return o, nil
	}
	return Order{}, ErrNotFound
}

// brokenStore always fails, to test the error path.
type brokenStore struct{}

func (brokenStore) Order(context.Context, string) (Order, error) {
	return Order{}, errors.New("connection refused")
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper() // failures are reported at the caller's line
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestGetOrder(t *testing.T) {
	h := Handler(fakeStore{"A1": {ID: "A1", Status: "shipped", Total: 450_00}})

	t.Run("found matches golden file", func(t *testing.T) {
		rec := get(t, h, "/orders/A1")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		want, err := os.ReadFile("testdata/order_A1.golden.json")
		if err != nil {
			t.Fatal(err)
		}
		if rec.Body.String() != string(want) {
			t.Errorf("body mismatch\n got: %s\nwant: %s", rec.Body, want)
		}
	})
	t.Run("missing is 404", func(t *testing.T) {
		if rec := get(t, h, "/orders/ZZ"); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
	t.Run("store failure is 500", func(t *testing.T) {
		if rec := get(t, Handler(brokenStore{}), "/orders/A1"); rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}

// A real HTTP round trip through a test server on localhost.
func TestGetOrderOverHTTP(t *testing.T) {
	srv := httptest.NewServer(Handler(fakeStore{"A1": {ID: "A1"}}))
	defer srv.Close()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/orders/A1", nil) // t.Context: Go 1.24+
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
}
