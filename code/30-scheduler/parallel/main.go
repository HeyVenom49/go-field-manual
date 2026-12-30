// CPU-bound work only speeds up with more Ps. Sum primes in 4 chunks with
// GOMAXPROCS=1 and then with GOMAXPROCS=4. (Timings are machine-dependent.)
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func countPrimes(lo, hi int) int {
	n := 0
	for x := max(lo, 2); x < hi; x++ {
		prime := true
		for d := 2; d*d <= x; d++ {
			if x%d == 0 {
				prime = false
				break
			}
		}
		if prime {
			n++
		}
	}
	return n
}

func run(procs int) (int, time.Duration) {
	runtime.GOMAXPROCS(procs)
	const limit, chunks = 2_000_000, 4
	counts := make([]int, chunks)
	start := time.Now()
	var wg sync.WaitGroup
	for c := range chunks {
		wg.Go(func() { counts[c] = countPrimes(c*limit/chunks, (c+1)*limit/chunks) })
	}
	wg.Wait()
	total := 0
	for _, n := range counts {
		total += n
	}
	return total, time.Since(start)
}

func main() {
	n1, t1 := run(1)
	n4, t4 := run(4)
	fmt.Println("primes below 2,000,000:", n1, n4)
	fmt.Printf("GOMAXPROCS=1: %v\nGOMAXPROCS=4: %v\nspeed-up: %.1fx\n",
		t1.Round(time.Millisecond), t4.Round(time.Millisecond), float64(t1)/float64(t4))
}
