// A pointer holds the memory address of a value. & takes an address, * follows it.
package main

import "fmt"

func main() {
	stock := 10
	p := &stock // p has type *int and holds stock's address

	fmt.Println("stock:", stock, "| *p:", *p)
	fmt.Println("p is an address:", p != nil)

	*p = 25 // write through the pointer: changes stock itself
	fmt.Println("stock after *p = 25:", stock)

	q := p // copying a pointer copies the address: both point to stock
	*q -= 5
	fmt.Println("stock after *q -= 5:", stock)

	n := new(int) // new(T) allocates a zero T and returns *T
	*n = 7
	fmt.Println("*n:", *n)

	var empty *int // the zero value of any pointer type is nil
	fmt.Println("empty == nil:", empty == nil)

	// p++ // compile error: Go has no pointer arithmetic
}
