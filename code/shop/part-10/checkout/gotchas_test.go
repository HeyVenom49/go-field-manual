package checkout_test

import (
	"context"
	"testing"

	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/payment"
)

// TestNoTypedNilError guards Topic 55's most famous trap. An error is an
// interface: a (type, value) pair. A function that returns a nil
// *OutOfStockError as its error returns (type *OutOfStockError, value
// nil), and that pair is not == nil. Every caller would see a failure on
// success. So on every success path, err must be a true nil.
func TestNoTypedNilError(t *testing.T) {
	ctx := context.Background()
	svc, store := newService(&payment.Fake{})
	svc.Keys = store // the idempotent path too (Topic 43)

	o, err := svc.Checkout(ctx, "cust_1", []order.Line{{SKU: "TEA-01", Qty: 1}}, "key-1")
	if err != nil {
		t.Fatalf("Checkout succeeded but err = %#v (%T), want a true nil", err, err)
	}
	if _, err := svc.Checkout(ctx, "cust_1", []order.Line{{SKU: "TEA-01", Qty: 1}}, "key-1"); err != nil {
		t.Errorf("the same key again: err = %#v (%T), want nil", err, err)
	}
	if err := store.PlaceOrder(ctx, order.Order{ID: "ord_x", CustomerID: "cust_1", Status: order.Pending,
		Lines: []order.Line{{SKU: "MUG-02", Qty: 1, Price: 19900}}, Total: 19900, CreatedAt: o.CreatedAt}); err != nil {
		t.Errorf("PlaceOrder succeeded but err = %#v (%T)", err, err)
	}
	if _, err := checkout.Quote(ctx, store, []order.Line{{SKU: "TEA-01", Qty: 1}}); err != nil {
		t.Errorf("Quote succeeded but err = %#v (%T)", err, err)
	}
	var _ error = (*checkout.OutOfStockError)(nil) // the type that could sneak through
}
