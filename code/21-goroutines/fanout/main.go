// Call several downstream services at the same time instead of one by one.
package main

import (
	"fmt"
	"sync"
	"time"
)

// fetch simulates a 100ms network call to another service.
func fetch(service string) string {
	time.Sleep(100 * time.Millisecond)
	return service + ": ok"
}

func main() {
	services := []string{"users", "orders", "inventory", "recommendations"}

	start := time.Now()
	for _, s := range services {
		fetch(s) // one after another: about 400ms
	}
	sequential := time.Since(start)

	start = time.Now()
	results := make([]string, len(services)) // each goroutine writes only its own index
	var wg sync.WaitGroup
	for i, s := range services {
		wg.Go(func() { results[i] = fetch(s) }) // i and s are per-iteration (Go 1.22+)
	}
	wg.Wait()
	concurrent := time.Since(start)

	for _, r := range results { // printed in a fixed order, from main only
		fmt.Println(r)
	}
	// 4 calls × 100ms: sequential can never be faster than 400ms, while
	// concurrent needs about 100ms, so the 400ms bound leaves a 4x margin.
	fmt.Println("sequential took at least 400ms:", sequential >= 400*time.Millisecond)
	fmt.Println("concurrent took under 400ms:", concurrent < 400*time.Millisecond)
}
