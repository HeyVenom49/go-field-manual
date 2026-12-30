package main

import (
	"slices"
	"testing"
)

func TestCategoryPaths(t *testing.T) {
	food := category{name: "Food", children: []category{
		{name: "Tea", children: []category{
			{name: "Green", children: []category{{name: "Matcha"}}},
			{name: "Black"},
		}},
		{name: "Snacks"},
	}}
	got := categoryPaths(food, "")
	want := []string{"Food", "Food/Tea", "Food/Tea/Green", "Food/Tea/Green/Matcha", "Food/Tea/Black", "Food/Snacks"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
