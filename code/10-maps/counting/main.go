// Counting and grouping: the bread and butter of maps in backends.
package main

import (
	"fmt"
	"maps"
	"slices"
)

type Request struct {
	UserID string
	Path   string
}

type Stats struct{ Hits, Errors int }

func main() {
	log := []Request{
		{"u1", "/orders"}, {"u2", "/login"}, {"u1", "/orders"},
		{"u3", "/orders"}, {"u1", "/cart"},
	}

	hits := map[string]int{}
	for _, r := range log {
		hits[r.UserID]++ // missing keys start at 0, so ++ just works
	}

	// Map iteration order is random: sort keys for stable output
	for _, user := range slices.Sorted(maps.Keys(hits)) {
		fmt.Printf("%s: %d requests\n", user, hits[user])
	}

	// Grouping: map of slices
	byPath := map[string][]string{}
	for _, r := range log {
		byPath[r.Path] = append(byPath[r.Path], r.UserID)
	}
	fmt.Println("users on /orders:", byPath["/orders"])

	// Struct values in a map are not addressable:
	stats := map[string]Stats{"api": {}}
	// stats["api"].Hits++ // compile error: cannot assign to struct field in map
	s := stats["api"]
	s.Hits++
	stats["api"] = s // read, modify, write back
	fmt.Printf("stats: %+v\n", stats["api"])
}
