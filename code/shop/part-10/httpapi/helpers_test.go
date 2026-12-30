package httpapi

import (
	"crypto/rand"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/payment"
)

// testShop is the whole API on top of a memory store, for tests.
type testShop struct {
	h      http.Handler
	store  *memstore.Store
	pay    *payment.Fake
	cookie *http.Cookie // set once the test client has logged in (Topic 38)
}

func newShop(t *testing.T) *testShop {
	t.Helper()
	store := memstore.New(
		catalog.Product{SKU: "TEA-01", Name: "Assam tea", Category: "Groceries/Tea", Price: 25000, Stock: 5},
		catalog.Product{SKU: "MUG-02", Name: "Steel mug", Category: "Kitchen", Price: 19900, Stock: 1},
		catalog.Product{SKU: "JAR-03", Name: "Glass jar", Category: "Kitchen", Price: 1250, Stock: 9},
	)
	pay := &payment.Fake{}
	svc := &checkout.Service{Store: store, Payments: pay}
	svc.Keys = store // Topic 43: idempotency keys
	s := &testShop{h: New(svc, store, WithLogger(slog.New(slog.DiscardHandler))), store: store, pay: pay}
	// Topic 38: orders need a logged-in customer, so the client signs up and logs in.
	s.cookie = s.login(t, "test@example.com", "test password 1")
	return s
}

// do sends one request through the API and returns the recorded response.
// hdr is pairs of header name and value.
func (s *testShop) do(t *testing.T, method, path, body string, hdr ...string) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	// Topic 43: orders need an Idempotency-Key; tests that don't pick one get a fresh one.
	if method == "POST" && path == "/v1/orders" && !slices.Contains(hdr, "Idempotency-Key") {
		req.Header.Set("Idempotency-Key", rand.Text())
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	if s.cookie != nil {
		req.AddCookie(s.cookie)
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, req)
	return w
}
