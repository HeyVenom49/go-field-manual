package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/you/dukaan/memstore"
)

func TestProductsImportExport(t *testing.T) {
	store := memstore.New()
	file := filepath.Join(t.TempDir(), "new.csv")
	os.WriteFile(file, []byte("sku,name,category,price,stock\ndal-06,Toor dal 1kg,Pantry,165.00,20\nTEA-01,Assam tea 250g,Tea,250.00,40\n"), 0o644)

	code, out, errOut := ctl(t, store, "products", "import", file)
	if code != 0 || out != "imported 2 products\n" {
		t.Fatalf("import = %d, stdout %q, stderr %q", code, out, errOut)
	}
	if p, err := store.GetProduct(context.Background(), "DAL-06"); err != nil || p.Price != 16500 {
		t.Errorf("DAL-06 = %+v, %v", p, err)
	}

	code, out, _ = ctl(t, store, "products", "export") // no file: stdout, for piping
	if code != 0 || !strings.HasPrefix(out, "sku,name,category,price,stock\nDAL-06,Toor dal 1kg,Pantry,165.00,20\n") {
		t.Errorf("export = %d, %q", code, out)
	}

	code, _, errOut = ctl(t, store, "products", "import", filepath.Join(t.TempDir(), "missing.csv"))
	if code != 1 || !strings.Contains(errOut, "no such file") {
		t.Errorf("missing file = %d, stderr %q", code, errOut)
	}
}
