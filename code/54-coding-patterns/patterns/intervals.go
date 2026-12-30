package patterns

import (
	"cmp"
	"slices"
)

// MergeIntervals merges overlapping or touching [start, end] intervals.
// Pattern: sort by start, then sweep once, extending the last merged
// interval or starting a new one. O(n log n).
func MergeIntervals(in [][2]int) [][2]int {
	if len(in) == 0 {
		return nil
	}
	slices.SortFunc(in, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	out := [][2]int{in[0]}
	for _, iv := range in[1:] {
		last := &out[len(out)-1]
		if iv[0] <= last[1] {
			last[1] = max(last[1], iv[1])
		} else {
			out = append(out, iv)
		}
	}
	return out
}
