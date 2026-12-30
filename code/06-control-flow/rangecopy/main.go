// The range value is a copy. Modifying it does not change the slice.
package main

import "fmt"

type Order struct {
	ID     int
	Status string
}

func main() {
	orders := []Order{{1, "pending"}, {2, "pending"}}

	for _, o := range orders {
		o.Status = "shipped" // changes the copy only
	}
	fmt.Println("after copy loop: ", orders)

	for i := range orders {
		orders[i].Status = "shipped" // index into the slice to change it
	}
	fmt.Println("after index loop:", orders)

	// Since Go 1.22 each iteration has its own loop variable,
	// so closures capture 0, 1, 2 (before 1.22 they all printed 3).
	var printers []func()
	for i := range 3 {
		printers = append(printers, func() { fmt.Print(i, " ") })
	}
	for _, p := range printers {
		p()
	}
	fmt.Println("<- per-iteration loop variables")
}
