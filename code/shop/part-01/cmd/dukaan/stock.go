package main

import "slices"

// missing lists the SKUs (sorted) that don't have enough stock for the cart.
// A SKU that isn't in the map reads as 0: the zero value of int.
func missing(stock map[string]int, items []lineItem) []string {
	var out []string
	for _, it := range items {
		if stock[it.sku] < it.qty {
			out = append(out, it.sku)
		}
	}
	slices.Sort(out) // map and cart order mean nothing; sorted is easy to read and test
	return out
}
