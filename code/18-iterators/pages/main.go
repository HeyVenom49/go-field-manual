// An iterator streams paginated results lazily: pages are fetched only as the
// loop needs them, and breaking out stops the fetching.
package main

import (
	"fmt"
	"iter"
)

type Order struct {
	ID    int
	Total int
}

// fetchPage simulates one API or DB call returning up to 3 orders.
func fetchPage(page int, calls *int) []Order {
	*calls++
	if page > 3 {
		return nil
	}
	var out []Order
	for i := range 3 {
		id := (page-1)*3 + i + 1
		out = append(out, Order{ID: id, Total: id * 1000})
	}
	return out
}

// AllOrders returns an iter.Seq[Order]: a func(yield func(Order) bool).
func AllOrders(calls *int) iter.Seq[Order] {
	return func(yield func(Order) bool) {
		for page := 1; ; page++ {
			batch := fetchPage(page, calls)
			if len(batch) == 0 {
				return
			}
			for _, o := range batch {
				if !yield(o) { // the loop body said stop (break/return)
					return
				}
			}
		}
	}
}

func main() {
	calls := 0
	sum := 0
	for o := range AllOrders(&calls) { // range-over-func (Go 1.23+)
		sum += o.Total
	}
	fmt.Println("all orders total:", sum, "| page fetches:", calls)

	calls = 0
	for o := range AllOrders(&calls) {
		if o.Total > 4000 {
			fmt.Println("first big order:", o.ID)
			break // yield returns false; the iterator stops fetching
		}
	}
	fmt.Println("page fetches after early break:", calls)
}
