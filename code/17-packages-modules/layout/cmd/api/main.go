// Command api is the service entry point: cmd/<name>/main.go is the conventional
// place for each binary. It wires packages together and holds no business logic.
package main

import (
	"errors"
	"fmt"
	"reflect"

	"goguide/17-packages-modules/layout/internal/order"
)

func main() {
	o := order.New(1001)
	o.Add(order.Line{SKU: "MUG-1", Price: 49900, Qty: 2})
	o.Add(order.Line{SKU: "TEE-9", Price: 79900, Qty: 1})

	total, err := o.Total()
	fmt.Println("order", o.ID, "total", total, err) // money.Cents prints via String()

	_, err = order.New(1002).Total()
	fmt.Println("empty order is ErrEmpty?", errors.Is(err, order.ErrEmpty))

	// import path = module path (goguide) + directory
	fmt.Println("package path:", reflect.TypeOf(order.Order{}).PkgPath())

	// o.lines   // compile error: o.lines undefined (cannot refer to unexported field)
	// order.sum // compile error: name sum not exported by package order
}
