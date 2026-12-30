// Package topn is exercise 23.
package topn

// TopN returns the names of the n highest scores: score high to low, ties by
// name A to Z. n larger than the map returns everyone; n <= 0 returns an
// empty, non-nil slice.
func TopN(scores map[string]int, n int) []string {
	panic("TODO: collect the keys, slices.SortFunc with cmp.Or (Topic 60)")
}
