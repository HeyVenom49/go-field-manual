// BROKEN ON PURPOSE: counter++ from many goroutines without synchronization.
// It is a read-modify-write, so concurrent updates get lost (a data race).
package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			for range 1000 {
				counter++ // DATA RACE
			}
		})
	}
	wg.Wait()
	fmt.Println("expected 1000000, got", counter)
}
