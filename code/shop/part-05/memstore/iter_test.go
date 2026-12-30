package memstore

import (
	"testing"

	"github.com/you/dukaan/catalog"
)

func TestAllInSKUOrder(t *testing.T) {
	s := New(catalog.Product{SKU: "C"}, catalog.Product{SKU: "A"}, catalog.Product{SKU: "B"})
	got := ""
	for p := range s.All() {
		got += p.SKU
	}
	if got != "ABC" {
		t.Errorf("All() order = %q, want ABC", got)
	}
}
