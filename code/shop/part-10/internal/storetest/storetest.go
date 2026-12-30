// Package storetest is one set of tests that every checkout.Store must
// pass. The memory store runs it now; the Postgres store runs the same
// tests in Part 7. If both pass, the shop behaves the same on either.
package storetest

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
)

// NewStore makes a fresh, empty store holding only the seed products.
type NewStore func(t *testing.T, seed ...catalog.Product) checkout.Store

var (
	tea = catalog.Product{SKU: "TEA-01", Name: "Assam tea", Category: "Groceries/Tea", Price: 25000, Stock: 5}
	mug = catalog.Product{SKU: "MUG-02", Name: "Steel mug", Category: "Kitchen", Price: 19900, Stock: 1}
)

func newOrder(id string, lines ...order.Line) order.Order {
	o := order.Order{ID: id, CustomerID: "cust_1", Lines: lines, Status: order.Pending}
	o.Total = o.Sum()
	return o
}

func stock(t *testing.T, s checkout.Store, sku string) int {
	t.Helper()
	p, err := s.GetProduct(context.Background(), sku)
	if err != nil {
		t.Fatalf("GetProduct(%s): %v", sku, err)
	}
	return p.Stock
}

// Run runs every case as a subtest, each on its own fresh store.
func Run(t *testing.T, newStore NewStore) {
	ctx := context.Background()

	t.Run("GetMissing", func(t *testing.T) {
		s := newStore(t, tea)
		if _, err := s.GetProduct(ctx, "NOPE-1"); !errors.Is(err, catalog.ErrNotFound) {
			t.Errorf("err = %v, want catalog.ErrNotFound", err)
		}
		if _, err := s.GetOrder(ctx, "ord_missing"); !errors.Is(err, order.ErrNotFound) {
			t.Errorf("err = %v, want order.ErrNotFound", err)
		}
	})

	t.Run("PlaceAndGet", func(t *testing.T) {
		s := newStore(t, tea, mug)
		o := newOrder("ord_1", order.Line{SKU: "TEA-01", Qty: 2, Price: 25000}, order.Line{SKU: "MUG-02", Qty: 1, Price: 19900})
		if err := s.PlaceOrder(ctx, o); err != nil {
			t.Fatal(err)
		}
		got, err := s.GetOrder(ctx, "ord_1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Total != 69900 || len(got.Lines) != 2 || got.Status != order.Pending || got.CustomerID != "cust_1" {
			t.Errorf("order = %+v", got)
		}
		if n := stock(t, s, "TEA-01"); n != 3 {
			t.Errorf("tea stock = %d, want 3", n)
		}
	})

	t.Run("OutOfStockLeavesStockAlone", func(t *testing.T) {
		s := newStore(t, tea, mug)
		o := newOrder("ord_1", order.Line{SKU: "TEA-01", Qty: 1, Price: 25000}, order.Line{SKU: "MUG-02", Qty: 2, Price: 19900})
		err := s.PlaceOrder(ctx, o)
		var oos *checkout.OutOfStockError
		if !errors.As(err, &oos) || oos.SKU != "MUG-02" || oos.Want != 2 || oos.Have != 1 {
			t.Fatalf("err = %v, want OutOfStockError for MUG-02 (want 2, have 1)", err)
		}
		if n := stock(t, s, "TEA-01"); n != 5 {
			t.Errorf("tea stock = %d, want 5: nothing may be taken when any line fails", n)
		}
		if _, err := s.GetOrder(ctx, "ord_1"); !errors.Is(err, order.ErrNotFound) {
			t.Errorf("a refused order was saved: err = %v", err)
		}
	})

	t.Run("CancelRestoresStock", func(t *testing.T) {
		s := newStore(t, tea)
		if err := s.PlaceOrder(ctx, newOrder("ord_1", order.Line{SKU: "TEA-01", Qty: 4, Price: 25000})); err != nil {
			t.Fatal(err)
		}
		if err := s.SetStatus(ctx, "ord_1", order.Cancelled); err != nil {
			t.Fatal(err)
		}
		if n := stock(t, s, "TEA-01"); n != 5 {
			t.Errorf("stock = %d, want 5 after cancel", n)
		}
		if o, _ := s.GetOrder(ctx, "ord_1"); o.Status != order.Cancelled {
			t.Errorf("status = %s, want cancelled", o.Status)
		}
	})

	t.Run("CancelTwiceRestoresOnce", func(t *testing.T) {
		s := newStore(t, tea)
		if err := s.PlaceOrder(ctx, newOrder("ord_1", order.Line{SKU: "TEA-01", Qty: 4, Price: 25000})); err != nil {
			t.Fatal(err)
		}
		if err := s.SetStatus(ctx, "ord_1", order.Cancelled); err != nil {
			t.Fatal(err)
		}
		if err := s.SetStatus(ctx, "ord_1", order.Cancelled); err == nil {
			t.Error("second cancel: want an error")
		}
		if n := stock(t, s, "TEA-01"); n != 5 {
			t.Errorf("stock = %d, want 5: stock came back twice", n)
		}
	})

	t.Run("ListPaging", func(t *testing.T) {
		s := newStore(t, tea, mug, catalog.Product{SKU: "JAR-03", Name: "Glass jar", Price: 1250, Stock: 9})
		p, err := s.ListProducts(ctx, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		// SKU order: JAR-03, MUG-02, TEA-01.
		if p.Total != 3 || p.Offset != 1 || p.Limit != 1 || len(p.Items) != 1 || p.Items[0].SKU != "MUG-02" {
			t.Errorf("page = %+v, want MUG-02 alone, total 3", p)
		}
		if p, _ := s.ListProducts(ctx, 0, 0); p.Limit != 20 || len(p.Items) != 3 {
			t.Errorf("limit 0: page = %+v, want limit 20 and all 3", p)
		}
		if p, _ := s.ListProducts(ctx, 10, 5); len(p.Items) != 0 || p.Total != 3 {
			t.Errorf("past the end: page = %+v, want no items, total 3", p)
		}
	})

	t.Run("ConcurrentNeverOversells", func(t *testing.T) {
		s := newStore(t, catalog.Product{SKU: "KETL-05", Name: "Kettle", Price: 129900, Stock: 10})
		var ok atomic.Int32
		var wg sync.WaitGroup
		for i := range 50 {
			wg.Go(func() {
				o := newOrder(fmt.Sprintf("ord_%d", i), order.Line{SKU: "KETL-05", Qty: 1, Price: 129900})
				err := s.PlaceOrder(ctx, o)
				switch {
				case err == nil:
					ok.Add(1)
				case !errors.Is(err, checkout.ErrOutOfStock):
					t.Errorf("unexpected error: %v", err)
				}
			})
		}
		wg.Wait()
		if ok.Load() != 10 {
			t.Errorf("%d orders succeeded, want exactly 10", ok.Load())
		}
		if n := stock(t, s, "KETL-05"); n != 0 {
			t.Errorf("stock = %d, want 0", n)
		}
	})
}
