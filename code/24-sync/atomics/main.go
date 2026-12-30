// sync/atomic: lock-free operations on single values. Faster than a mutex for
// simple counters and for swapping a pointer to immutable data.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Config struct {
	RateLimit int
	Region    string
}

func main() {
	var requests atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 100 {
				requests.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("requests:", requests.Load())

	// Hot-reload config: readers Load the current pointer, a writer Stores a new one.
	var cfg atomic.Pointer[Config]
	cfg.Store(&Config{RateLimit: 100, Region: "ap-south-1"})

	old := cfg.Load()
	cfg.Store(&Config{RateLimit: 250, Region: "ap-south-1"}) // never mutate a published Config
	fmt.Println("old:", old.RateLimit, "new:", cfg.Load().RateLimit)

	// Compare-and-swap: only succeeds if the value is still what we expect
	var state atomic.Int32 // 0 = idle, 1 = running
	fmt.Println("first start:", state.CompareAndSwap(0, 1))
	fmt.Println("second start:", state.CompareAndSwap(0, 1)) // already running
}
