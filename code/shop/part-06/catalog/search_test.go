package catalog

import (
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	items, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	if got := Search(items, "ASSAM tea"); len(got) != 1 || got[0].SKU != "TEA-01" {
		t.Errorf(`Search "ASSAM tea" = %v`, got)
	}
	if got := Search(items, "tea mug"); len(got) != 0 {
		t.Errorf(`Search "tea mug" = %v, want none`, got)
	}
}

func TestSortBy(t *testing.T) {
	items := []Product{{SKU: "C-3", Name: "Chai", Price: 500}, {SKU: "A-1", Name: "Atta", Price: 900}, {SKU: "B-2", Name: "Bread", Price: 500}}
	order := func() string {
		s := ""
		for _, p := range items {
			s += p.SKU + " "
		}
		return s
	}
	if err := SortBy(items, "price"); err != nil || order() != "B-2 C-3 A-1 " {
		t.Errorf("by price: %s, %v", order(), err)
	}
	if err := SortBy(items, "name"); err != nil || order() != "A-1 B-2 C-3 " {
		t.Errorf("by name: %s, %v", order(), err)
	}
	if err := SortBy(items, "colour"); err == nil {
		t.Error("by colour: want an error")
	}
}
