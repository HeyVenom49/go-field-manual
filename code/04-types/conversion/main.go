// Go never converts between types implicitly. You write T(value).
package main

import (
	"fmt"
	"strconv"
)

func main() {
	var qty int = 3
	var price float64 = 19.99

	// total := qty * price // compile error: mismatched types int and float64
	total := float64(qty) * price
	fmt.Printf("total: %.2f\n", total)

	// float -> int truncates toward zero (it does not round)
	neg := -2.7 // int(-2.7) on a constant would not even compile
	fmt.Println("int(19.99) =", int(price), "| int(-2.7) =", int(neg))

	var small int32 = 1000
	var big int64 = int64(small) // even int32 -> int64 needs a conversion
	fmt.Println("int64:", big)

	// Numbers <-> strings use strconv, NOT string(n)
	s := strconv.Itoa(65)
	fmt.Printf("strconv.Itoa(65) = %q, string(rune(65)) = %q\n", s, string(rune(65)))

	n, err := strconv.Atoi("42x")
	fmt.Println("Atoi(\"42x\"):", n, err)

	f, _ := strconv.ParseFloat("2.50", 64)
	fmt.Println("ParseFloat:", f, "| FormatFloat:", strconv.FormatFloat(f, 'f', 2, 64))
}
