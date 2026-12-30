package catalog

import (
	"bytes"
	"errors"
	"iter"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodCSV = "sku,name,category,price,stock\nTEA-01,Assam tea 250g,Tea,250.00,40\nMUG-02,\"Steel mug, large\",Kitchen,199.50,12\n"

func TestImportReportsLine(t *testing.T) {
	bad := "sku,name,category,price,stock\nTEA-01,Assam tea,Tea,250.00,40\nMUG-02,Steel mug,Kitchen,lots,12\n"
	var seen []string
	n, err := ReadCSV(strings.NewReader(bad), 1<<20, func(p Product) error {
		seen = append(seen, p.SKU)
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("err = %v, want one naming line 3", err)
	}
	// Streaming: the good line before the mistake was already handed over.
	if n != 1 || len(seen) != 1 {
		t.Errorf("n = %d, seen %v; want the 1 good product", n, seen)
	}
}

func TestImportTooBig(t *testing.T) {
	big := "sku,name,category,price,stock\n" + strings.Repeat("TEA-01,Assam tea,Tea,250.00,40\n", 1000) // about 31 KB
	_, err := ReadCSV(strings.NewReader(big), 1000, func(Product) error { return nil })
	if !errors.Is(err, ErrTooBig) {
		t.Errorf("err = %v, want ErrTooBig", err)
	}
	if _, err := ReadCSV(strings.NewReader(goodCSV), int64(len(goodCSV)), func(Product) error { return nil }); err != nil {
		t.Errorf("a file exactly at the limit: %v", err)
	}
}

func TestExportRoundTrip(t *testing.T) {
	var in []Product
	if _, err := ReadCSV(strings.NewReader(goodCSV), 1<<20, func(p Product) error { in = append(in, p); return nil }); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, all(in, nil)); err != nil {
		t.Fatal(err)
	}
	if buf.String() != goodCSV {
		t.Errorf("export =\n%s\nwant the file we imported:\n%s", buf.String(), goodCSV)
	}
}

func TestExportAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.csv")
	os.WriteFile(path, []byte("the old export\n"), 0o644)

	// The store fails halfway through the listing.
	in := []Product{{SKU: "TEA-01", Name: "Assam tea", Category: "Tea", Price: 25000, Stock: 40}}
	err := ExportFile(path, all(in, errors.New("database went away")))
	if err == nil {
		t.Fatal("want the store's error")
	}
	if b, _ := os.ReadFile(path); string(b) != "the old export\n" {
		t.Errorf("file = %q: a failed export must leave the old file alone", b)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("%d files in the folder, want 1: the temporary file must be removed", len(entries))
	}

	if err := ExportFile(path, all(in, nil)); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); !strings.HasPrefix(string(b), "sku,name,category,price,stock\nTEA-01,") {
		t.Errorf("file = %q", b)
	}
}

// all yields the products, then fail if it isn't nil.
func all(ps []Product, fail error) iter.Seq2[Product, error] {
	return func(yield func(Product, error) bool) {
		for _, p := range ps {
			if !yield(p, nil) {
				return
			}
		}
		if fail != nil {
			yield(Product{}, fail)
		}
	}
}
