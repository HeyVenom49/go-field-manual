// Deliberately buggy code that compiles but that `go vet` catches.
// It lives under testdata/ so the guide's builds skip it.
package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	n  int
}

// BUG: the receiver is a value, so each call locks a copy of the mutex.
func (c Counter) Inc() { c.mu.Lock(); c.n++; c.mu.Unlock() }

type User struct {
	Email string `json:"email" db:"email`
}

func main() {
	var c Counter
	c.Inc()
	orderID, total := "A1", 450.0
	fmt.Printf("order %d total %.2f\n", orderID, total) // BUG: %d with a string
	fmt.Println("done %s", orderID)                     // BUG: Println with a format verb
	_ = User{}
}
