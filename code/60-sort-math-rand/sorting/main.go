// Sorting with the slices package (Go 1.21+), multi-key comparisons with
// cmp.Or (Go 1.22+), stability, binary search, and the older sort package.
package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"

	"goguide/60-sort-math-rand/leaderboard"
)

type Order struct {
	ID     int
	City   string
	Amount int
}

func main() {
	nums := []int{42, 7, 19, 7, 3}
	slices.Sort(nums) // in place, ascending
	fmt.Println(nums, slices.IsSorted(nums))

	words := []string{"banana", "apple", "Cherry"}
	slices.Sort(words) // byte order: uppercase before lowercase
	fmt.Println(words)
	slices.SortFunc(words, func(a, b string) int { return cmp.Compare(strings.ToLower(a), strings.ToLower(b)) })
	fmt.Println(words)

	// Descending: swap the arguments, or sort then reverse.
	slices.SortFunc(nums, func(a, b int) int { return cmp.Compare(b, a) })
	fmt.Println(nums)

	// Stable sort keeps equal elements in their original order.
	orders := []Order{{1, "Pune", 300}, {2, "Delhi", 120}, {3, "Pune", 120}, {4, "Delhi", 300}, {5, "Agra", 120}}
	slices.SortStableFunc(orders, func(a, b Order) int { return cmp.Compare(a.Amount, b.Amount) })
	fmt.Println("by amount, stable:", ids(orders)) // 2,3,5 keep their order among the 120s

	// Several keys: cmp.Or returns the first non-zero comparison.
	slices.SortFunc(orders, func(a, b Order) int {
		return cmp.Or(cmp.Compare(a.City, b.City), cmp.Compare(b.Amount, a.Amount))
	})
	for _, o := range orders {
		fmt.Printf("  %-6s %4d  #%d\n", o.City, o.Amount, o.ID)
	}

	// Binary search needs sorted input: O(log n) instead of O(n).
	sorted := []int{3, 7, 7, 19, 42}
	i, found := slices.BinarySearch(sorted, 19)
	j, found2 := slices.BinarySearch(sorted, 20)
	fmt.Println(i, found, "|", j, found2, "(20 would go at index", j, "to keep it sorted)")

	// You'll still see the sort package in older code.
	legacy := []int{5, 2, 8}
	sort.Ints(legacy)
	people := []string{"zoe", "ben", "asha"}
	sort.Slice(people, func(i, j int) bool { return people[i] < people[j] }) // less func, not -1/0/+1
	fmt.Println(legacy, people)

	ranked := leaderboard.Rank([]leaderboard.Player{
		{Name: "ravi", Score: 90, JoinedAt: 3},
		{Name: "asha", Score: 120, JoinedAt: 5},
		{Name: "zoe", Score: 90, JoinedAt: 1},
	})
	fmt.Println(ranked)
}

func ids(os []Order) []int {
	out := make([]int, len(os))
	for i, o := range os {
		out[i] = o.ID
	}
	return out
}
