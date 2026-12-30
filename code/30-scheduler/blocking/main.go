// Blocked goroutines don't occupy a P. With a single P, 1000 goroutines that
// each sleep (or wait on network I/O) for 50ms all finish in about 50ms total.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1)

	start := time.Now()
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			time.Sleep(50 * time.Millisecond) // parked: the P runs someone else
		})
	}
	wg.Wait()
	elapsed := time.Since(start)

	fmt.Println("1000 goroutines × 50ms of waiting, 1 P")
	fmt.Println("finished in under 500ms (not 50s):", elapsed < 500*time.Millisecond)
}
