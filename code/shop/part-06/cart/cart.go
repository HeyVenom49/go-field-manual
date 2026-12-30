// Package cart holds what a customer wants to buy before checkout.
package cart

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/you/dukaan/internal/sku"
	"github.com/you/dukaan/order"
)

// MaxQty stops typos like 1000 instead of 10 from becoming real orders.
const MaxQty = 999

// Cart maps SKUs to quantities. Use New: the zero Cart has a nil map.
type Cart struct {
	qty map[string]int
}

// New returns an empty cart.
func New() *Cart {
	return &Cart{qty: map[string]int{}}
}

// Add puts qty of a product in the cart. The same SKU twice adds up.
func (c *Cart) Add(code string, qty int) error {
	s, err := sku.Normalize(code)
	if err != nil {
		return err
	}
	if qty < 1 {
		return errors.New("qty must be at least 1")
	}
	if c.qty[s]+qty > MaxQty {
		return fmt.Errorf("qty over %d", MaxQty)
	}
	c.qty[s] += qty
	return nil
}

// Remove takes a product out of the cart.
func (c *Cart) Remove(code string) {
	if s, err := sku.Normalize(code); err == nil {
		delete(c.qty, s)
	}
}

// Lines lists the cart sorted by SKU. Prices are left at zero: checkout
// fills them in from the store, so a cart can never set its own price.
func (c *Cart) Lines() []order.Line {
	var out []order.Line
	for _, s := range slices.Sorted(maps.Keys(c.qty)) {
		out = append(out, order.Line{SKU: s, Qty: c.qty[s]})
	}
	return out
}
