package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/you/dukaan/cache"
	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/httpapi"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/payment"
)

// The cache may be a few minutes stale; money must never be. Checkout
// reads prices and stock from the store, so a stale cached price is
// never what the customer pays.
func TestCheckoutReadsStoreNotCache(t *testing.T) {
	ctx := context.Background()
	raw := memstore.New(catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 25000, Stock: 5})
	api := withCache(raw, cache.NewMemory())
	h := newHandlerForTest(raw, api)

	get := func() string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/products/TEA-01", nil))
		return w.Body.String()
	}
	get() // cached at ₹250
	// Another copy of the shop changes the price straight in the database,
	// so this copy's cache isn't told.
	raw.UpsertProduct(ctx, catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 30000, Stock: 5})
	if !strings.Contains(get(), `"price":25000`) {
		t.Fatal("test setup: the product page should still show the cached price")
	}
	svc := &checkout.Service{Store: raw, Payments: &payment.Fake{}}
	o, err := svc.Checkout(ctx, "cust_1", []order.Line{{SKU: "TEA-01", Qty: 1}}, "k1")
	if err != nil || o.Total != 30000 {
		t.Errorf("charged %d (%v), want 30000: checkout must use the store's price", o.Total, err)
	}
}

func newHandlerForTest(raw *memstore.Store, api httpapi.Store) http.Handler {
	svc := &checkout.Service{Store: raw, Payments: &payment.Fake{}}
	return httpapi.New(svc, api, httpapi.WithLogger(slog.New(slog.DiscardHandler)))
}
