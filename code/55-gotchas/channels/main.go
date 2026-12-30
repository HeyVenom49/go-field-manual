// Channel rules worth memorizing: receiving from a closed channel returns
// the zero value immediately; a nil channel blocks forever (useful in
// select); and `break` inside select only exits the select.
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int, 2)
	ch <- 1
	close(ch)
	v, ok := <-ch
	fmt.Println("buffered value after close:", v, ok)
	v, ok = <-ch
	fmt.Println("then the zero value:", v, ok, "(ok=false means closed and drained)")

	// Sending on a closed channel panics; closing twice panics too.
	func() {
		defer func() { fmt.Println("send on closed channel:", recover()) }()
		ch <- 2
	}()

	// A nil channel in select is never ready: a way to disable a case.
	var disabled chan int
	select {
	case <-disabled:
		fmt.Println("never")
	case <-time.After(10 * time.Millisecond):
		fmt.Println("nil channel case was skipped")
	}

	// break in select exits the select, not the for loop. Use a label.
	data := make(chan int)
	go func() {
		for i := range 3 {
			data <- i
		}
		close(data)
	}()
	count := 0
loop:
	for {
		select {
		case _, ok := <-data:
			if !ok {
				break loop // without the label, this would spin forever
			}
			count++
		}
	}
	fmt.Println("received", count, "values, then stopped")
}
