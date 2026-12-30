package storetest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
)

// OrderLister is a store that can also list one customer's orders.
type OrderLister interface {
	checkout.Store
	ListOrders(ctx context.Context, customerID string, limit int) ([]order.Order, error)
}

// RunListOrders checks ListOrders: only that customer's orders, newest
// first, at most limit of them.
func RunListOrders(t *testing.T, newStore func(t *testing.T, seed ...catalog.Product) OrderLister) {
	ctx := context.Background()
	s := newStore(t, tea)
	start := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)
	for i, cust := range []string{"cust_1", "cust_2", "cust_1", "cust_1"} {
		o := newOrder(fmt.Sprintf("ord_%d", i), order.Line{SKU: "TEA-01", Qty: 1, Price: 25000})
		o.CustomerID = cust
		o.Touch(start.Add(time.Duration(i) * time.Minute))
		if err := s.PlaceOrder(ctx, o); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListOrders(ctx, "cust_1", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "ord_3" || got[1].ID != "ord_2" || len(got[0].Lines) != 1 {
		t.Errorf("ListOrders = %+v, want ord_3 then ord_2, with their lines", got)
	}
	if none, _ := s.ListOrders(ctx, "cust_9", 10); len(none) != 0 {
		t.Errorf("unknown customer: got %d orders", len(none))
	}
}
