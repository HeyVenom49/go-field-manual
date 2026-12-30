// Semaphore: a buffered channel limits how many goroutines run a section at
// once, e.g. at most 3 concurrent calls to a partner API.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	sem := make(chan struct{}, 3) // capacity = max concurrency
	var inFlight, maxSeen atomic.Int32
	var wg sync.WaitGroup

	for range 12 {
		wg.Go(func() {
			sem <- struct{}{}        // acquire: blocks while 3 are running
			defer func() { <-sem }() // release

			n := inFlight.Add(1)
			for { // record the highest concurrency observed
				m := maxSeen.Load()
				if n <= m || maxSeen.CompareAndSwap(m, n) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond) // the partner API call
			inFlight.Add(-1)
		})
	}
	wg.Wait()
	// The guarantee is an upper bound; the exact peak depends on scheduling.
	fmt.Println("calls made: 12 | never more than 3 at once:", maxSeen.Load() <= 3)
}
