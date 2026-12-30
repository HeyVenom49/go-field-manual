// Package money formats amounts stored as integer cents.
package money

import "fmt"

// Cents is an amount of money in the smallest currency unit.
type Cents int64

// String implements fmt.Stringer, e.g. 49900 → "₹499.00".
func (c Cents) String() string {
	return fmt.Sprintf("₹%d.%02d", c/100, c%100)
}
