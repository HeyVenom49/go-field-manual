package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/you/dukaan/internal/sku"
	"github.com/you/dukaan/money"
)

var csvHeader = []string{"sku", "name", "category", "price", "stock"}

// ParseCSV reads a catalog file. Errors name the line with the mistake.
func ParseCSV(r io.Reader) ([]Product, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(csvHeader)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("line 1: %w", err)
	}
	if !slices.Equal(header, csvHeader) {
		return nil, errors.New("line 1: header must be sku,name,category,price,stock")
	}
	var out []Product
	for line := 2; ; line++ {
		rec, err := cr.Read()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		code, err := sku.Normalize(rec[0])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		price, err := money.Parse(rec[3])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		stock, err := strconv.Atoi(rec[4])
		if err != nil || stock < 0 {
			return nil, fmt.Errorf("line %d: bad stock %q", line, rec[4])
		}
		out = append(out, Product{SKU: code, Name: rec[1], Category: rec[2], Price: price, Stock: stock})
	}
}
