// Package workerpool is exercise 40.
package workerpool

import "sync"

// WorkerPool applies f to every job using a fixed number of goroutines
// (workers <= 0 means 1) and returns the results in the same order as jobs.
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	workers = max(1, workers)
	results := make([]int, len(jobs))
	idx := make(chan int) // send job indexes, so each result knows its slot
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range idx { // ends when idx is closed
				results[i] = f(jobs[i]) // distinct indexes: no race
			}
		})
	}
	for i := range jobs {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return results
}
