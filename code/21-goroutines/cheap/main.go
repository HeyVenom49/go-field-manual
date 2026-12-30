// Goroutines are cheap: starting 100,000 of them is routine.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var (
		wg   sync.WaitGroup
		done atomic.Int64 // safe concurrent counter (Topic 24)
	)
	for range 100_000 {
		wg.Go(func() {
			done.Add(1)
		})
	}
	wg.Wait()
	fmt.Println("goroutines completed:", done.Load())
}
