// Map basics: create, read, the comma-ok idiom, delete, and the nil-map trap.
package main

import "fmt"

func main() {
	prices := map[string]int{ // map literal: key type string, value type int
		"latte": 250,
		"mocha": 280,
	}
	stock := make(map[string]int, 100) // make with a size hint (pre-sizes the table)

	prices["chai"] = 120         // insert
	prices["latte"] = 260        // update
	fmt.Println(prices["latte"]) // read

	// Reading a missing key returns the zero value, not an error
	fmt.Println("espresso:", prices["espresso"])

	// comma-ok tells "missing" apart from "present with zero value"
	stock["chai"] = 0
	if qty, ok := stock["chai"]; ok {
		fmt.Println("chai is tracked, qty", qty)
	}
	if _, ok := stock["mocha"]; !ok {
		fmt.Println("mocha is not tracked at all")
	}

	delete(prices, "mocha")          // no-op if the key is missing
	fmt.Println(len(prices), prices) // fmt prints maps with sorted keys

	var cache map[string]string // nil map: reads work, writes panic
	fmt.Println("read from nil map:", cache["x"] == "")
	defer func() { fmt.Println("recovered:", recover()) }()
	cache["x"] = "boom"
}
