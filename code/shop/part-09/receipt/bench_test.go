package receipt

import (
	"fmt"
	"testing"

	"github.com/you/dukaan/order"
)

// A big order: 20 lines, like a monthly grocery cart.
func bigOrder() order.Order {
	o := order.Order{ID: "ord_42"}
	for i := range 20 {
		o.Lines = append(o.Lines, order.Line{SKU: fmt.Sprintf("SKU-%02d", i), Qty: i + 1, Price: 12550})
	}
	return o
}

func BenchmarkRender(b *testing.B) {
	o := bigOrder()
	for b.Loop() { // Go 1.24+: runs the body enough times to time it
		Render(o)
	}
}

func TestRenderAllocs(t *testing.T) {
	o := bigOrder()
	n := testing.AllocsPerRun(100, func() { Render(o) })
	t.Logf("allocations per Render: %.0f", n)
	if n > 1 { // was 136 before Topic 28; the one left is the builder's Grow
		t.Errorf("Render made %.0f allocations, want at most 1", n)
	}
}
