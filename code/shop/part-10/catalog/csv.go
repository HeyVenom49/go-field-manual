package catalog

import "io"

var csvHeader = []string{"sku", "name", "category", "price", "stock"}

// ParseCSV reads a whole catalog file into memory. Errors name the line
// with the mistake. For big files, ReadCSV streams instead.
func ParseCSV(r io.Reader) ([]Product, error) {
	var out []Product
	if _, err := ReadCSV(r, -1, func(p Product) error {
		out = append(out, p)
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}
