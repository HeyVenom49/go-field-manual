package main

import "testing"

func skus(items []catalogEntry) string {
	s := ""
	for _, it := range items {
		s += it.sku + " "
	}
	return s
}

func TestSortEntries(t *testing.T) {
	items := []catalogEntry{
		{sku: "C-3", name: "Chai", price: 500},
		{sku: "A-1", name: "Atta", price: 900},
		{sku: "B-2", name: "Bread", price: 500},
	}
	if err := sortEntries(items, "price"); err != nil {
		t.Fatal(err)
	}
	if got, want := skus(items), "B-2 C-3 A-1 "; got != want { // same price: by name
		t.Errorf("by price: %s, want %s", got, want)
	}
	if err := sortEntries(items, "name"); err != nil {
		t.Fatal(err)
	}
	if got, want := skus(items), "A-1 B-2 C-3 "; got != want {
		t.Errorf("by name: %s, want %s", got, want)
	}
	if err := sortEntries(items, "colour"); err == nil {
		t.Error(`sortEntries by "colour": want an error`)
	}
}
