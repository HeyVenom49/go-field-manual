// A goroutine leak: the caller gives up (an error, a timeout) and never
// receives, so the worker blocks forever on its send. Count them with
// runtime.NumGoroutine, then fix it with a buffer of 1.
package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

var errValidation = errors.New("invalid input")

// validate pretends every request in this demo fails validation.
func validate(id int) error { return fmt.Errorf("id %d: %w", id, errValidation) }

// fetchLeaky starts a lookup, but returns early on a validation error
// without ever reading the result channel.
func fetchLeaky(id int) error {
	ch := make(chan string)                          // unbuffered
	go func() { ch <- fmt.Sprintf("user-%d", id) }() // blocks forever if nobody receives
	if err := validate(id); err != nil {
		return err // early return: ch is never read
	}
	<-ch
	return nil
}

func fetchFixed(id int) error {
	ch := make(chan string, 1) // the send always succeeds, so the goroutine exits
	go func() { ch <- fmt.Sprintf("user-%d", id) }()
	if err := validate(id); err != nil {
		return err
	}
	<-ch
	return nil
}

// settle waits (up to 1s) until the goroutine count stops changing at `want`.
func settle(want int) int {
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() != want && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	return runtime.NumGoroutine()
}

func main() {
	base := runtime.NumGoroutine()

	for i := range 100 {
		_ = fetchLeaky(i)
	}
	fmt.Println("leaky: goroutines stuck forever:", settle(base+100)-base)

	base = runtime.NumGoroutine()
	for i := range 100 {
		_ = fetchFixed(i)
	}
	fmt.Println("fixed: goroutines left behind:", settle(base)-base)
}
