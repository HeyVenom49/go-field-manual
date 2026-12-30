package main

import (
	"strings"
	"testing"
)

const sampleCSV = `sku,name,category,price,stock
tea-01,Assam tea 250g,Tea,250.00,40
MUG-02,Steel mug,Kitchen,199,12
`

func TestParseCatalog(t *testing.T) {
	got, err := parseCatalog(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2", len(got))
	}
	want := catalogEntry{sku: "TEA-01", name: "Assam tea 250g", category: "Tea", price: 25000, stock: 40}
	if got[0] != want {
		t.Errorf("got[0] = %+v, want %+v", got[0], want)
	}
	if got[1].price != 19900 {
		t.Errorf("price \"199\" = %d paise, want 19900", got[1].price)
	}

	bad := map[string]string{
		"bad price":  "sku,name,category,price,stock\nTEA-01,Tea,Tea,12.505,1\n",
		"bad stock":  "sku,name,category,price,stock\nTEA-01,Tea,Tea,12,-1\n",
		"bad sku":    "sku,name,category,price,stock\nTEA-01,Tea,Tea,12,1\nT 2,Tea,Tea,12,1\n",
		"bad header": "code,name,category,price,stock\n",
	}
	for name, in := range bad {
		_, err := parseCatalog(strings.NewReader(in))
		if err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	_, err = parseCatalog(strings.NewReader(bad["bad sku"]))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("bad sku error = %v, want it to name line 3", err)
	}
}

func TestParsePrice(t *testing.T) {
	ok := map[string]paise{"12.50": 1250, "12.5": 1250, "12": 1200, "0.05": 5, "1234.00": 123400}
	for in, want := range ok {
		if got, err := parsePrice(in); err != nil || got != want {
			t.Errorf("parsePrice(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "12.505", "-1", "1.2.3", ".5"} {
		if got, err := parsePrice(in); err == nil {
			t.Errorf("parsePrice(%q) = %d, want an error", in, got)
		}
	}
}

func TestSearch(t *testing.T) {
	items, err := parseCatalog(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	if got := search(items, "ASSAM tea"); len(got) != 1 || got[0].sku != "TEA-01" {
		t.Errorf(`search "ASSAM tea" = %v, want TEA-01`, got)
	}
	if got := search(items, "tea mug"); len(got) != 0 {
		t.Errorf(`search "tea mug" = %v, want none: every word must match`, got)
	}
	if got := search(items, "kitchen"); len(got) != 1 || got[0].sku != "MUG-02" {
		t.Errorf(`search "kitchen" = %v, want MUG-02 (category matches too)`, got)
	}
}
