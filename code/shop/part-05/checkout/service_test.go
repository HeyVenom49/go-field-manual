package checkout_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/payment"
)

var errDeclined = errors.New("card declined")

func newService(pay *payment.Fake) (*checkout.Service, *memstore.Store) {
	store := memstore.New(
		catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 25000, Stock: 5},
		catalog.Product{SKU: "MUG-02", Name: "Steel mug", Price: 19900, Stock: 1},
	)
	n := 0
	svc := &checkout.Service{
		Store:    store,
		Payments: pay,
		Now:      func() time.Time { return time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC) },
		NewID:    func() string { n++; return "ord_" + string(rune('0'+n)) },
	}
	return svc, store
}

func stock(t *testing.T, s *memstore.Store, sku string) int {
	t.Helper()
	p, err := s.GetProduct(context.Background(), sku)
	if err != nil {
		t.Fatal(err)
	}
	return p.Stock
}

func TestCheckoutHappyPath(t *testing.T) {
	svc, store := newService(&payment.Fake{})
	// The cart's prices are zero: checkout must use the store's prices.
	o, err := svc.Checkout(context.Background(), "cust_1", []order.Line{{SKU: "TEA-01", Qty: 2}, {SKU: "MUG-02", Qty: 1}}, "key-1")
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != order.Paid || o.ID != "ord_1" || o.CustomerID != "cust_1" {
		t.Errorf("order = %+v", o)
	}
	if o.Total != 69900 { // 2 × ₹250 + ₹199; prices already include GST
		t.Errorf("Total = %d, want 69900", o.Total)
	}
	if o.CreatedAt.IsZero() {
		t.Error("CreatedAt not set")
	}
	saved, _ := store.GetOrder(context.Background(), "ord_1")
	if saved.Status != order.Paid {
		t.Errorf("stored status = %s, want paid", saved.Status)
	}
	if got := stock(t, store, "TEA-01"); got != 3 {
		t.Errorf("tea stock = %d, want 3", got)
	}
}

func TestCheckoutEmpty(t *testing.T) {
	svc, _ := newService(&payment.Fake{})
	_, err := svc.Checkout(context.Background(), "cust_1", nil, "k")
	if !errors.Is(err, checkout.ErrEmptyCart) {
		t.Errorf("err = %v, want ErrEmptyCart", err)
	}
	_, err = svc.Checkout(context.Background(), "cust_1", []order.Line{{SKU: "TEA-01", Qty: 0}}, "k")
	if !errors.Is(err, checkout.ErrBadQty) {
		t.Errorf("qty 0: err = %v, want ErrBadQty", err)
	}
}

func TestCheckoutOutOfStock(t *testing.T) {
	svc, store := newService(&payment.Fake{})
	_, err := svc.Checkout(context.Background(), "cust_1", []order.Line{{SKU: "TEA-01", Qty: 1}, {SKU: "MUG-02", Qty: 3}}, "k")
	if !errors.Is(err, checkout.ErrOutOfStock) {
		t.Fatalf("err = %v, want ErrOutOfStock", err)
	}
	var oos *checkout.OutOfStockError
	if !errors.As(err, &oos) || oos.SKU != "MUG-02" || oos.Want != 3 || oos.Have != 1 {
		t.Errorf("OutOfStockError = %+v, want MUG-02 want 3 have 1", oos)
	}
	if got := stock(t, store, "TEA-01"); got != 5 {
		t.Errorf("tea stock = %d, want 5 (nothing taken)", got)
	}
}

func TestCheckoutUnknownSKU(t *testing.T) {
	svc, _ := newService(&payment.Fake{})
	_, err := svc.Checkout(context.Background(), "cust_1", []order.Line{{SKU: "NOPE-1", Qty: 1}}, "k")
	if !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("err = %v, want catalog.ErrNotFound", err)
	}
}

func TestCheckoutPaymentFails(t *testing.T) {
	svc, store := newService(&payment.Fake{Fail: errDeclined})
	_, err := svc.Checkout(context.Background(), "cust_1", []order.Line{{SKU: "TEA-01", Qty: 2}}, "k")
	if !errors.Is(err, checkout.ErrPayment) || !errors.Is(err, errDeclined) {
		t.Fatalf("err = %v, want both ErrPayment and the provider's error", err)
	}
	if got := stock(t, store, "TEA-01"); got != 5 {
		t.Errorf("tea stock = %d, want 5 (given back)", got)
	}
	o, _ := store.GetOrder(context.Background(), "ord_1")
	if o.Status != order.Cancelled {
		t.Errorf("order status = %s, want cancelled", o.Status)
	}
}
