// Deferred calls run when the function returns, last-in first-out.
// Their arguments are evaluated when the defer statement runs, not later.
package main

import "fmt"

func main() {
	fmt.Println("start")
	for i := range 3 {
		defer fmt.Println("deferred", i) // pushed onto a stack: runs 2, 1, 0
	}

	status := "pending"
	defer fmt.Println("status argument evaluated early:", status)
	defer func() { fmt.Println("closure reads the latest value:", status) }()
	status = "paid"

	fmt.Println("end of main body")
}
