// Package workerpool is exercise 40.
package workerpool

// WorkerPool applies f to every job using a fixed number of goroutines
// (workers <= 0 means 1) and returns the results in the same order as jobs.
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	panic("TODO: workers read job indexes from a channel (Topic 26)")
}
