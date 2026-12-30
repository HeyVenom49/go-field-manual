package patterns

// ValidParens reports whether every (, [ and { is closed in the right order.
// Pattern: a stack (a slice: append to push, s[:len(s)-1] to pop). O(n).
func ValidParens(s string) bool {
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	var stack []rune
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			stack = append(stack, r)
		case ')', ']', '}':
			if len(stack) == 0 || stack[len(stack)-1] != pairs[r] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}
