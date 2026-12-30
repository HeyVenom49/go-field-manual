package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/money"
	"github.com/you/dukaan/payment"
)

// BenchmarkListProducts asks for page 6 of a 5,000-product catalog, the
// way a customer browsing the shop does.
func BenchmarkListProducts(b *testing.B) {
	items := make([]catalog.Product, 5000)
	for i := range items {
		items[i] = catalog.Product{SKU: fmt.Sprintf("SKU-%05d", i), Name: "Product", Category: "Pantry", Price: money.Paise(1000 + i), Stock: 10}
	}
	store := memstore.New(items...)
	h := New(&checkout.Service{Store: store, Payments: &payment.Fake{}}, store, WithLogger(slog.New(slog.DiscardHandler)))
	req := httptest.NewRequest("GET", "/v1/products?offset=100&limit=20", nil)
	b.ReportAllocs()
	for b.Loop() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			b.Fatal(w.Code)
		}
	}
}
