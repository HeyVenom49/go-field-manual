// Package minmax is exercise 05.
package minmax

// MinMax returns the smallest and largest of nums. With no numbers it
// returns 0, 0, false.
func MinMax(nums ...int) (min, max int, ok bool) {
	if len(nums) == 0 {
		return 0, 0, false
	}
	min, max = nums[0], nums[0] // start from a real value, not 0
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return min, max, true
}
