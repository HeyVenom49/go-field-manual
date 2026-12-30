// Escape analysis: the compiler decides whether a value can live on the
// goroutine's stack (cheap, freed on return) or must go to the heap (GC'd).
// See which: go build -gcflags=-m ./28-memory/escape
package main

import "fmt"

type Order struct {
	ID    int
	Total int
}

// Stays on the stack: the value never outlives the call.
func totalWithTax(o Order) int {
	tax := o.Total * 18 / 100
	return o.Total + tax
}

// Escapes: returning a pointer means the Order must outlive this frame.
func newOrder(id, total int) *Order {
	o := Order{ID: id, Total: total} // moved to heap
	return &o                        // perfectly safe in Go (no dangling pointer)
}

// Escapes: storing in a package-level variable keeps it alive.
var lastOrder *Order

func remember(o *Order) { lastOrder = o }

func main() {
	fmt.Println("with tax:", totalWithTax(Order{ID: 1, Total: 1000}))

	o := newOrder(2, 2500)
	remember(o)
	fmt.Println("last order:", lastOrder.ID, lastOrder.Total)
}
