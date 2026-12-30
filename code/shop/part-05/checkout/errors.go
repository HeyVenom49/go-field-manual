package checkout

import (
	"errors"
	"fmt"
)

// Errors a caller can check with errors.Is. Each one means something
// different to a customer, so each one gets its own value.
var (
	ErrEmptyCart  = errors.New("checkout: cart is empty")
	ErrBadQty     = errors.New("checkout: quantity must be 1 to 999")
	ErrOutOfStock = errors.New("checkout: out of stock")
	ErrPayment    = errors.New("checkout: payment failed")
)

// OutOfStockError says which product ran out, so the shop can tell the
// customer exactly what to change. errors.Is(err, ErrOutOfStock) is true
// for it, and errors.As gets the details out.
type OutOfStockError struct {
	SKU        string
	Want, Have int
}

func (e *OutOfStockError) Error() string {
	return fmt.Sprintf("checkout: not enough %s: want %d, have %d", e.SKU, e.Want, e.Have)
}

// Is makes errors.Is(err, ErrOutOfStock) match this error.
func (e *OutOfStockError) Is(target error) bool {
	return target == ErrOutOfStock
}
