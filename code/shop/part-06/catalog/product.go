// Package catalog is what the shop sells: products, and ways to load,
// search and sort them.
package catalog

import (
	"errors"

	"github.com/you/dukaan/money"
)

// ErrNotFound means there is no product with that SKU.
var ErrNotFound = errors.New("catalog: product not found")

// Product is one thing the shop sells. The fields start with capital
// letters, so code in other packages can read them.
type Product struct {
	SKU      string
	Name     string
	Category string
	Price    money.Paise // includes GST
	Stock    int
}

// Has reports whether at least n are in stock. It only reads the
// product, so a value receiver (a copy) is fine.
func (p Product) Has(n int) bool {
	return p.Stock >= n
}

// Take removes n from stock if there are enough. It changes the
// product, so it needs a pointer receiver.
func (p *Product) Take(n int) bool {
	if !p.Has(n) {
		return false
	}
	p.Stock -= n
	return true
}
