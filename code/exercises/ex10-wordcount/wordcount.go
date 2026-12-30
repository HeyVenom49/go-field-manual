// Package wordcount is exercise 10.
package wordcount

import (
	"strings"
	"unicode"
)

// WordCount counts words in text, ignoring case. A word is a run of letters;
// everything else (spaces, digits, punctuation) separates words. It never
// returns nil.
func WordCount(text string) map[string]int {
	counts := make(map[string]int)
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	for _, w := range words {
		counts[w]++ // a missing key reads as 0
	}
	return counts
}
