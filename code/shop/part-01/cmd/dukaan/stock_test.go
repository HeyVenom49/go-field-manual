package main

import (
	"slices"
	"testing"
)

func TestMissing(t *testing.T) {
	stock := map[string]int{"TEA-01": 5, "MUG-02": 0, "JAR-03": 2}
	items := []lineItem{{"TEA-01", 5}, {"MUG-02", 1}, {"JAR-03", 3}, {"PAN-04", 1}}
	got := missing(stock, items)
	want := []string{"JAR-03", "MUG-02", "PAN-04"} // sorted; PAN-04 isn't in the map, so it has 0
	if !slices.Equal(got, want) {
		t.Fatalf("missing = %v, want %v", got, want)
	}
	if got := missing(stock, []lineItem{{"TEA-01", 1}}); len(got) != 0 {
		t.Fatalf("missing = %v, want none", got)
	}
}
