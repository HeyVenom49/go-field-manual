package catalog

import (
	"strings"
	"testing"

	"github.com/you/dukaan/internal/sku"
)

// FuzzParseCSV feeds the catalog reader random files. Whatever it gets,
// it must not panic, and every product it accepts must be sane.
func FuzzParseCSV(f *testing.F) {
	f.Add("sku,name,category,price,stock\nTEA-01,Assam tea,Groceries/Tea,250.00,40\n")
	f.Add("sku,name,category,price,stock\n tea-01 ,\"Tea, Assam\",x,0.05,0\n")
	f.Add("sku,name,category,price,stock\nTEA-01,a,b,-1.00,1\n")
	f.Add("sku,name\n")
	f.Add("")
	f.Fuzz(func(t *testing.T, data string) {
		products, err := ParseCSV(strings.NewReader(data))
		if err != nil {
			return // refusing bad input is fine; panicking isn't
		}
		for _, p := range products {
			if p.Price < 0 {
				t.Errorf("accepted negative price %d for %q", p.Price, p.SKU)
			}
			if p.Stock < 0 {
				t.Errorf("accepted negative stock %d", p.Stock)
			}
			if n, err := sku.Normalize(p.SKU); err != nil || n != p.SKU {
				t.Errorf("SKU %q is not normalized", p.SKU)
			}
		}
	})
}
