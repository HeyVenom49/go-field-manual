// Package reversestring is exercise 12.
package reversestring

// ReverseString reverses s rune by rune, so multi-byte characters stay intact.
func ReverseString(s string) string {
	r := []rune(s) // reversing bytes would split multi-byte characters
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
