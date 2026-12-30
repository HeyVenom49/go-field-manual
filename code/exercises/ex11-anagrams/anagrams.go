// Package anagrams is exercise 11.
package anagrams

import (
	"slices"
	"strings"
)

// GroupAnagrams groups words that are anagrams of each other. Each group is
// sorted, and the groups are sorted by their first word.
func GroupAnagrams(words []string) [][]string {
	groups := map[string][]string{}
	for _, w := range words {
		key := []rune(w)
		slices.Sort(key) // anagrams have the same letters in sorted order
		groups[string(key)] = append(groups[string(key)], w)
	}
	out := make([][]string, 0, len(groups))
	for _, g := range groups { // map order is random, so sort afterwards
		slices.Sort(g)
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b []string) int { return strings.Compare(a[0], b[0]) })
	return out
}
