// Package average is exercise 03.
package average

// Average returns the mean of nums, or 0 for an empty slice.
func Average(nums []int) float64 {
	if len(nums) == 0 {
		return 0 // avoid dividing by zero (which would give NaN for floats)
	}
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return float64(sum) / float64(len(nums)) // convert before dividing
}
