// Package order holds the order domain logic. Being under internal/, it can
// only be imported by code inside the layout/ tree.
package order

import (
	"errors"

	"goguide/17-packages-modules/layout/internal/platform/money"
)

// ErrEmpty is returned when an order has no lines. Exported: callers can check it.
var ErrEmpty = errors.New("order has no lines")

// Line is one product in an order.
type Line struct {
	SKU   string
	Price money.Cents
	Qty   int
}

// Order is exported; its lines field is not, so other packages can't bypass Add.
type Order struct {
	ID    int
	lines []Line
}

// New creates an empty order.
func New(id int) *Order { return &Order{ID: id} }

// Add appends a line, ignoring non-positive quantities.
func (o *Order) Add(l Line) {
	if l.Qty > 0 {
		o.lines = append(o.lines, l)
	}
}

// Total returns the order total, or ErrEmpty.
func (o *Order) Total() (money.Cents, error) {
	if len(o.lines) == 0 {
		return 0, ErrEmpty
	}
	return sum(o.lines), nil
}

// sum is unexported: an implementation detail of this package.
func sum(lines []Line) money.Cents {
	var t money.Cents
	for _, l := range lines {
		t += l.Price * money.Cents(l.Qty)
	}
	return t
}
