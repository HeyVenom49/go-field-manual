// Why money must not be float64: binary floating point can't store 0.1 exactly.
package main

import "fmt"

func main() {
	fmt.Println("0.1 + 0.2 =", 0.1+0.2) // constants: computed exactly at compile time

	a, b := 0.1, 0.2 // float64 variables: computed at run time in binary
	fmt.Println("a + b     =", a+b, "| equal to 0.3?", a+b == 0.3)

	// Adding 10 cents a thousand times drifts
	var total float64
	for range 1000 {
		total += 0.10
	}
	fmt.Println("float total:", total)

	// Store money as integer minor units (paise / cents)
	var cents int64
	for range 1000 {
		cents += 10
	}
	fmt.Printf("int total:   %d.%02d\n", cents/100, cents%100)
}
