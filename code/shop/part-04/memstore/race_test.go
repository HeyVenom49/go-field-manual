package memstore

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

// 100 customers try to buy the last 10 kettles at the same moment.
func TestPlaceOrderConcurrentNeverOversells(t *testing.T) {
	ctx := context.Background()
	s := New(catalog.Product{SKU: "KETL-05", Price: 129900, Stock: 10})
	var ok, out atomic.Int32
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			o := order.Order{ID: fmt.Sprintf("o%d", i), Status: order.Pending, Lines: []order.Line{{SKU: "KETL-05", Qty: 1}}}
			err := s.PlaceOrder(ctx, o)
			switch {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, checkout.ErrOutOfStock):
				out.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
	wg.Wait()
	p, _ := s.GetProduct(ctx, "KETL-05")
	if ok.Load() != 10 || out.Load() != 90 || p.Stock != 0 {
		t.Errorf("sold %d, refused %d, stock left %d; want 10, 90, 0", ok.Load(), out.Load(), p.Stock)
	}
}
