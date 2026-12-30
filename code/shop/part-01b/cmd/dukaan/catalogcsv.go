package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// catalogEntry is one row of the shop's catalog file.
type catalogEntry struct {
	sku, name, category string
	price               paise
	stock               int
}

var catalogHeader = []string{"sku", "name", "category", "price", "stock"}

// priceRE matches rupees with up to two decimals: "12", "12.5", "12.50".
// Compiled once, when the program starts.
var priceRE = regexp.MustCompile(`^([0-9]+)(?:\.([0-9]{1,2}))?$`)

// parsePrice turns "12.50" into 1250 paise without ever using a float.
func parsePrice(s string) (paise, error) {
	m := priceRE.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("bad price %q", s)
	}
	rupees, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("bad price %q: %w", s, err)
	}
	// Pad the decimals to two digits: "" → "00", "5" → "50" (12.5 is ₹12.50).
	p, _ := strconv.Atoi((m[2] + "00")[:2])
	return paise(rupees*100 + int64(p)), nil
}

// parseCatalog reads a CSV catalog. Errors name the line, so whoever
// edits the file can find the mistake.
func parseCatalog(r io.Reader) ([]catalogEntry, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(catalogHeader)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("line 1: %w", err)
	}
	if !slices.Equal(header, catalogHeader) {
		return nil, errors.New("line 1: header must be sku,name,category,price,stock")
	}
	var out []catalogEntry
	for line := 2; ; line++ {
		rec, err := cr.Read()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		sku, err := normalizeSKU(rec[0])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		price, err := parsePrice(rec[3])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		stock, err := strconv.Atoi(rec[4])
		if err != nil || stock < 0 {
			return nil, fmt.Errorf("line %d: bad stock %q", line, rec[4])
		}
		out = append(out, catalogEntry{sku: sku, name: rec[1], category: rec[2], price: price, stock: stock})
	}
}

// search finds entries where every word of q appears in the SKU, name or
// category, ignoring upper and lower case.
func search(items []catalogEntry, q string) []catalogEntry {
	words := strings.Fields(strings.ToLower(q))
	var out []catalogEntry
	for _, it := range items {
		text := strings.ToLower(it.sku + " " + it.name + " " + it.category)
		all := true
		for _, w := range words {
			if !strings.Contains(text, w) {
				all = false
				break
			}
		}
		if all {
			out = append(out, it)
		}
	}
	return out
}
