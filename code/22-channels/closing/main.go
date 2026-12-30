// The sender closes a channel to say "no more values". Receivers use range
// or the comma-ok form to notice.
package main

import "fmt"

func produce(n int) <-chan int { // returns a receive-only channel
	out := make(chan int)
	go func() {
		defer close(out) // the sender (and only the sender) closes
		for i := 1; i <= n; i++ {
			out <- i * 100
		}
	}()
	return out
}

func main() {
	total := 0
	for v := range produce(4) { // the loop ends when the channel is closed and drained
		total += v
	}
	fmt.Println("total:", total)

	ch := make(chan int, 1)
	ch <- 42
	close(ch)
	v, ok := <-ch
	fmt.Println(v, ok) // buffered value still delivered after close
	v, ok = <-ch
	fmt.Println(v, ok) // closed and empty: zero value, ok == false

	defer func() { fmt.Println("recovered:", recover()) }()
	ch <- 1 // sending on a closed channel panics
}
