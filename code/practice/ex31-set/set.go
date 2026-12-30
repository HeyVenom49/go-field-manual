// Package set is exercise 31.
package set

import "cmp"

// Set is a set of ordered values.
type Set[T cmp.Ordered] struct {
	// TODO: a map makes a good set
}

// NewSet returns a set containing items.
func NewSet[T cmp.Ordered](items ...T) *Set[T] { panic("TODO") }

// Add puts v in the set; adding it again does nothing.
func (s *Set[T]) Add(v T) { panic("TODO") }

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool { panic("TODO") }

// Len returns the number of values in the set.
func (s *Set[T]) Len() int { panic("TODO") }

// Items returns the values in ascending order.
func (s *Set[T]) Items() []T { panic("TODO: map order is random, so sort") }
