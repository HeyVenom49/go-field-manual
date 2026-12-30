// Package parallelsum is exercise 36.
package parallelsum

import "sync"

// ParallelSum adds nums by splitting them into parts pieces summed in
// separate goroutines. parts <= 0 means 1; more parts than numbers is fine.
func ParallelSum(nums []int, parts int) int {
	parts = max(1, min(parts, len(nums)))
	sums := make([]int, parts) // each goroutine writes only its own index: no race
	size := (len(nums) + parts - 1) / parts
	var wg sync.WaitGroup
	for p := range parts {
		lo, hi := min(p*size, len(nums)), min((p+1)*size, len(nums))
		wg.Go(func() { // Go 1.25+: Add, go and Done in one call
			for _, n := range nums[lo:hi] {
				sums[p] += n
			}
		})
	}
	wg.Wait()
	total := 0
	for _, s := range sums {
		total += s
	}
	return total
}
