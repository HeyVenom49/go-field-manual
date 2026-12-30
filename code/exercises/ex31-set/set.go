// Package set is exercise 31.
package set

import (
	"cmp"
	"maps"
	"slices"
)

// Set is a set of ordered values.
type Set[T cmp.Ordered] struct {
	m map[T]struct{} // struct{} takes no space: only the keys matter
}

// NewSet returns a set containing items.
func NewSet[T cmp.Ordered](items ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(items))}
	for _, v := range items {
		s.Add(v)
	}
	return s
}

// Add puts v in the set; adding it again does nothing.
func (s *Set[T]) Add(v T) { s.m[v] = struct{}{} }

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Len returns the number of values in the set.
func (s *Set[T]) Len() int { return len(s.m) }

// Items returns the values in ascending order.
func (s *Set[T]) Items() []T { return slices.Sorted(maps.Keys(s.m)) }
