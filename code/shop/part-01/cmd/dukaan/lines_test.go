package main

import (
	"slices"
	"testing"
)

func TestAddLine(t *testing.T) {
	var items []lineItem
	items = addLine(items, lineItem{sku: "TEA-01", qty: 2})
	items = addLine(items, lineItem{sku: "MUG-02", qty: 1})
	items = addLine(items, lineItem{sku: "TEA-01", qty: 1})
	want := []lineItem{{"TEA-01", 3}, {"MUG-02", 1}}
	if !slices.Equal(items, want) {
		t.Fatalf("items = %v, want %v", items, want)
	}
}

func TestRemoveLine(t *testing.T) {
	items := []lineItem{{"A", 1}, {"B", 2}, {"C", 3}}
	got := removeLine(items, "B")
	want := []lineItem{{"A", 1}, {"C", 3}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
