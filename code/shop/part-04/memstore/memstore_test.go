package memstore

import (
	"context"
	"errors"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
)

// The compiler checks this line: *Store must have every method of checkout.Store.
var _ checkout.Store = (*Store)(nil)

func newShop() *Store {
	return New(
		catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 25000, Stock: 5},
		catalog.Product{SKU: "MUG-02", Name: "Steel mug", Price: 19900, Stock: 1},
	)
}

func stockOf(t *testing.T, s *Store, sku string) int {
	t.Helper()
	p, err := s.GetProduct(context.Background(), sku)
	if err != nil {
		t.Fatal(err)
	}
	return p.Stock
}

func TestPlaceOrderReservesStock(t *testing.T) {
	ctx := context.Background()
	s := newShop()
	o := order.Order{ID: "o1", Status: order.Pending, Lines: []order.Line{{SKU: "TEA-01", Qty: 2, Price: 25000}}}
	if err := s.PlaceOrder(ctx, o); err != nil {
		t.Fatal(err)
	}
	if got := stockOf(t, s, "TEA-01"); got != 3 {
		t.Errorf("stock after order = %d, want 3", got)
	}
	got, err := s.GetOrder(ctx, "o1")
	if err != nil || got.Status != order.Pending || len(got.Lines) != 1 {
		t.Errorf("GetOrder = %+v, %v", got, err)
	}

	// Not enough mugs: nothing at all is taken, not even the tea.
	big := order.Order{ID: "o2", Status: order.Pending, Lines: []order.Line{{SKU: "TEA-01", Qty: 1}, {SKU: "MUG-02", Qty: 2}}}
	if err := s.PlaceOrder(ctx, big); err == nil {
		t.Fatal("want an error for 2 mugs when 1 is left")
	}
	if got := stockOf(t, s, "TEA-01"); got != 3 {
		t.Errorf("failed order changed tea stock to %d, want 3", got)
	}

	missing := order.Order{ID: "o3", Status: order.Pending, Lines: []order.Line{{SKU: "NOPE-1", Qty: 1}}}
	if err := s.PlaceOrder(ctx, missing); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("unknown SKU: err = %v, want catalog.ErrNotFound", err)
	}
}

func TestCancelRestoresStock(t *testing.T) {
	ctx := context.Background()
	s := newShop()
	o := order.Order{ID: "o1", Status: order.Pending, Lines: []order.Line{{SKU: "TEA-01", Qty: 2}}}
	if err := s.PlaceOrder(ctx, o); err != nil {
		t.Fatal(err)
	}
	if err := s.SetStatus(ctx, "o1", order.Cancelled); err != nil {
		t.Fatal(err)
	}
	if err := s.SetStatus(ctx, "o1", order.Cancelled); err == nil {
		t.Error("cancelling twice: want an error")
	}
	if got := stockOf(t, s, "TEA-01"); got != 5 {
		t.Errorf("stock after cancel = %d, want 5 (restored once)", got)
	}
	if _, err := s.GetOrder(ctx, "nope"); !errors.Is(err, order.ErrNotFound) {
		t.Errorf("GetOrder(nope) err = %v, want order.ErrNotFound", err)
	}
}
