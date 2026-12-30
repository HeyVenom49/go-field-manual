package catalog

import (
	"strings"
	"testing"
)

const sampleCSV = `sku,name,category,price,stock
tea-01,Assam tea 250g,Tea,250.00,40
MUG-02,Steel mug,Kitchen,199,12
`

func TestParseCSV(t *testing.T) {
	got, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	want := Product{SKU: "TEA-01", Name: "Assam tea 250g", Category: "Tea", Price: 25000, Stock: 40}
	if len(got) != 2 || got[0] != want || got[1].Price != 19900 {
		t.Fatalf("got %+v", got)
	}
	_, err = ParseCSV(strings.NewReader("sku,name,category,price,stock\nTEA-01,Tea,Tea,12,1\nT 2,Tea,Tea,12,1\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("bad sku error = %v, want it to name line 3", err)
	}
	for name, in := range map[string]string{
		"bad price":  "sku,name,category,price,stock\nTEA-01,Tea,Tea,12.505,1\n",
		"bad stock":  "sku,name,category,price,stock\nTEA-01,Tea,Tea,12,-1\n",
		"bad header": "code,name,category,price,stock\n",
	} {
		if _, err := ParseCSV(strings.NewReader(in)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
