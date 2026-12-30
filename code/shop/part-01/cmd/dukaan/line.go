package main

import "errors"

// maxQty stops typos like 1000 instead of 10 from becoming real orders.
const maxQty = 999

// lineTotal is price × quantity for one line of a cart.
// It returns an error instead of a wrong number when qty makes no sense.
func lineTotal(price paise, qty int) (paise, error) {
	if qty < 1 {
		return 0, errors.New("qty must be at least 1")
	}
	if qty > maxQty {
		return 0, errors.New("qty over 999")
	}
	return price * paise(qty), nil
}
