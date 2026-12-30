// `go generate` runs the command in the //go:generate comment below. The
// output file is committed, so normal builds never need the generator.
package main

import "fmt"

//go:generate go run ./gen

type OrderStatus int

const (
	Pending OrderStatus = iota
	Paid
	Shipped
	Cancelled
)

func main() {
	for _, s := range []OrderStatus{Pending, Paid, Shipped, Cancelled} {
		fmt.Printf("%d → %v\n", s, s) // %v calls the generated String method
	}
}
