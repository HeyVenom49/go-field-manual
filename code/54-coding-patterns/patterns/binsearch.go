package patterns

// SearchRotated finds target in a sorted array that was rotated at an
// unknown pivot (e.g. [4 5 6 7 0 1 2]), or returns -1.
// Pattern: binary search. At every step one half is still sorted; check
// whether the target lies in that half. O(log n).
func SearchRotated(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2 // avoids overflow of (lo+hi) on huge arrays
		switch {
		case nums[mid] == target:
			return mid
		case nums[lo] <= nums[mid]: // left half sorted
			if nums[lo] <= target && target < nums[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		default: // right half sorted
			if nums[mid] < target && target <= nums[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	return -1
}
