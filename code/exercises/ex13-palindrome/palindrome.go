// Package palindrome is exercise 13.
package palindrome

import "unicode"

// IsPalindrome reports whether s reads the same backwards, looking only at
// letters and digits and ignoring case. Works for any Unicode text.
func IsPalindrome(s string) bool {
	var r []rune
	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			r = append(r, unicode.ToLower(c))
		}
	}
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}
	return true
}
