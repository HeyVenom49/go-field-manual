// Package store shows Go's visibility rule: Capitalized names are exported
// (usable from other packages); lowercase names are private to this package.
package store

// Store is exported: other packages can use it.
type Store struct {
	Name  string         // exported field
	items map[string]int // unexported: only code in package store can touch it
}

// New is the conventional constructor name. It initializes the private map.
func New(name string) *Store {
	return &Store{Name: name, items: map[string]int{}}
}

// Add is an exported method.
func (s *Store) Add(sku string, qty int) {
	s.items[sku] += qty
	s.audit(sku)
}

// Count is exported; it reads the private map for callers.
func (s *Store) Count(sku string) int { return s.items[sku] }

// audit is unexported: a helper only this package can call.
func (s *Store) audit(sku string) { _ = sku }
