package patterns

// LongestUniqueSubstring returns the length (in runes) of the longest
// substring without a repeated character.
// Pattern: sliding window. Grow the right edge; when a repeat enters, jump
// the left edge past the previous occurrence. O(n) time.
func LongestUniqueSubstring(s string) int {
	last := map[rune]int{} // rune → index of its last occurrence
	best, left := 0, 0
	for right, r := range []rune(s) { // runes, so "é" counts as one character
		if i, ok := last[r]; ok && i >= left {
			left = i + 1
		}
		last[r] = right
		best = max(best, right-left+1)
	}
	return best
}
