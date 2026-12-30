package patterns

// TwoSum returns the indices of two numbers that add up to target.
// Pattern: hash map of "value → index seen so far". O(n) time, O(n) space,
// instead of O(n²) checking every pair.
func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			return []int{j, i}
		}
		seen[n] = i
	}
	return nil
}
