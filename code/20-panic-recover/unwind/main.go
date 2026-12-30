// A panic unwinds the stack, running deferred calls (LIFO). recover() inside a
// deferred function stops the panic and lets the function return normally.
package main

import "fmt"

func step(name string) { fmt.Println("defer:", name) }

func process(orderID int) (err error) {
	defer step("release lock")
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("process order %d: recovered: %v", orderID, r) // set the named result
		}
	}()
	defer step("close file")

	fmt.Println("processing", orderID)
	if orderID == 0 {
		panic("order id must not be zero") // a bug: callers should never pass 0
	}
	return nil
}

func main() {
	fmt.Println("result:", process(7))
	fmt.Println("---")
	fmt.Println("result:", process(0))
	fmt.Println("main keeps running")
}
