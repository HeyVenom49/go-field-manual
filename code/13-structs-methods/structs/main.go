// Structs group related fields into one type. They are values: assignment copies them.
package main

import (
	"fmt"
	"time"
)

type Address struct {
	City, Country string
}

type Customer struct {
	ID      int
	Name    string
	Email   string
	Address Address   // nested struct (a value, copied with the customer)
	Joined  time.Time // zero value: January 1, year 1
}

func main() {
	// Named fields: order doesn't matter, missing fields get zero values
	c := Customer{ID: 1, Name: "Asha", Address: Address{City: "Pune", Country: "IN"}}
	fmt.Printf("%+v\n", c.Address)
	fmt.Println("email empty?", c.Email == "", "| joined zero?", c.Joined.IsZero())

	d := c // copies every field, including the nested Address
	d.Address.City = "Mumbai"
	fmt.Println("c:", c.Address.City, "| d:", d.Address.City)

	// Structs are comparable with == when all their fields are
	fmt.Println("same address?", c.Address == Address{"Pune", "IN"})

	// Anonymous struct: handy for one-off shapes like test cases or JSON payloads
	tests := []struct {
		in   int
		want string
	}{{200, "ok"}, {404, "not found"}}
	for _, tc := range tests {
		fmt.Println(tc.in, "→", tc.want)
	}

	var empty struct{} // zero bytes; used for sets and signal channels
	fmt.Printf("%T %v\n", empty, empty)
}
