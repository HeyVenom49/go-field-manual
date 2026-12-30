package catalog

import (
	"slices"
	"testing"
)

func TestInCategory(t *testing.T) {
	all := []Product{
		{SKU: "A", Category: "Tea"}, {SKU: "B", Category: "Kitchen"},
		{SKU: "C", Category: "Tea"}, {SKU: "D", Category: "Tea"},
	}
	var got []string
	for p := range InCategory(slices.Values(all), "Tea") {
		got = append(got, p.SKU)
		if len(got) == 2 {
			break // the iterator must stop here, not keep going
		}
	}
	if !slices.Equal(got, []string{"A", "C"}) {
		t.Errorf("got %v, want [A C]", got)
	}
}
