// Package topn is exercise 23.
package topn

import (
	"cmp"
	"maps"
	"slices"
)

// TopN returns the names of the n highest scores: score high to low, ties by
// name A to Z. n larger than the map returns everyone; n <= 0 returns an
// empty, non-nil slice.
func TopN(scores map[string]int, n int) []string {
	names := slices.Collect(maps.Keys(scores)) // map order is random
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(scores[b], scores[a]), cmp.Compare(a, b))
	})
	return names[:max(0, min(n, len(names)))]
}
