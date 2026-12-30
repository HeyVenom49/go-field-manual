package catalog

import (
	"slices"
	"testing"
)

func TestPaths(t *testing.T) {
	food := Category{Name: "Food", Children: []Category{
		{Name: "Tea", Children: []Category{{Name: "Green", Children: []Category{{Name: "Matcha"}}}, {Name: "Black"}}},
		{Name: "Snacks"},
	}}
	want := []string{"Food", "Food/Tea", "Food/Tea/Green", "Food/Tea/Green/Matcha", "Food/Tea/Black", "Food/Snacks"}
	if got := food.Paths(); !slices.Equal(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
