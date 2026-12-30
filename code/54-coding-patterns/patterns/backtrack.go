package patterns

import "slices"

// Permutations returns every ordering of nums, in lexical order of choice.
// Pattern: backtracking. Choose an unused element, recurse, un-choose.
// O(n · n!): there are n! results of length n.
func Permutations(nums []int) [][]int {
	var out [][]int
	cur := make([]int, 0, len(nums))
	used := make([]bool, len(nums))
	var walk func()
	walk = func() {
		if len(cur) == len(nums) {
			out = append(out, slices.Clone(cur)) // copy: cur keeps changing
			return
		}
		for i, n := range nums {
			if used[i] {
				continue
			}
			used[i] = true
			cur = append(cur, n)
			walk()
			cur = cur[:len(cur)-1] // un-choose
			used[i] = false
		}
	}
	walk()
	return out
}
