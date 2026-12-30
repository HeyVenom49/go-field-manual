// Package order describes an order and the lines in it.
package order

import (
	"errors"

	"github.com/you/dukaan/money"
)

// ErrNotFound means there is no order with that ID.
var ErrNotFound = errors.New("order: not found")

// Status is where an order is in its life.
type Status string

const (
	Pending   Status = "pending"   // stock is reserved, not paid yet
	Paid      Status = "paid"      // payment went through
	Cancelled Status = "cancelled" // stock went back on the shelf
)

// Line is one product in an order, with the price it was sold at.
type Line struct {
	SKU   string
	Qty   int
	Price money.Paise
}

// Order is a customer's purchase.
type Order struct {
	Timestamps // embedded: CreatedAt, UpdatedAt and Touch come with it
	ID         string
	CustomerID string
	Lines      []Line
	Total      money.Paise
	Status     Status
}

// Sum adds up price × quantity over all lines.
func (o Order) Sum() money.Paise {
	var total money.Paise
	for _, l := range o.Lines {
		total += l.Price * money.Paise(l.Qty)
	}
	return total
}
