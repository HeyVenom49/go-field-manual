package memstore

import (
	"context"
	"testing"

	"github.com/you/dukaan/catalog"
)

// Topic 49 keeps a sorted SKU index so a page doesn't copy the catalog.
// A product added later must land in the index, in SKU order.
func TestListAfterUpsert(t *testing.T) {
	ctx := context.Background()
	s := New(catalog.Product{SKU: "MUG-02", Name: "Steel mug", Price: 19900, Stock: 1})
	s.UpsertProduct(ctx, catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 25000, Stock: 5})
	s.UpsertProduct(ctx, catalog.Product{SKU: "JAR-03", Name: "Glass jar", Price: 1250, Stock: 9})
	s.UpsertProduct(ctx, catalog.Product{SKU: "MUG-02", Name: "Steel mug (new)", Price: 19900, Stock: 1}) // an update, not a new SKU
	p, _ := s.ListProducts(ctx, 0, 10)
	var got []string
	for _, prod := range p.Items {
		got = append(got, prod.SKU+" "+prod.Name)
	}
	want := []string{"JAR-03 Glass jar", "MUG-02 Steel mug (new)", "TEA-01 Assam tea"}
	if p.Total != 3 || len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("list = %q (total %d), want %q", got, p.Total, want)
	}
	n := 0
	for range s.All() {
		n++
	}
	if n != 3 {
		t.Errorf("All yielded %d products, want 3", n)
	}
}
