// BROKEN ON PURPOSE: a data race on a shared session counter.
// Run with: go run -race ./27-races-leaks/race
package main

import (
	"fmt"
	"sync"
)

type Sessions struct {
	active int // read and written by many goroutines with no lock
}

func main() {
	s := &Sessions{}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			s.active++ // write from goroutine A and goroutine B: DATA RACE
		})
	}
	wg.Wait()
	fmt.Println("active sessions:", s.active)
}
