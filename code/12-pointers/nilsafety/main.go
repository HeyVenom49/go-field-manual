// Dereferencing a nil pointer panics. Check before you follow it.
package main

import "fmt"

type Address struct{ City string }

type Customer struct {
	Name    string
	Address *Address // optional: may be nil
}

func city(c *Customer) string {
	if c == nil || c.Address == nil { // short-circuit makes this safe
		return "unknown"
	}
	return c.Address.City
}

func main() {
	withAddr := &Customer{Name: "Asha", Address: &Address{City: "Pune"}}
	noAddr := &Customer{Name: "Ravi"}

	fmt.Println(city(withAddr), city(noAddr), city(nil))

	defer func() { fmt.Println("recovered:", recover()) }()
	fmt.Println(noAddr.Address.City) // nil pointer dereference: panic
}
