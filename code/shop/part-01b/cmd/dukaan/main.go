// Command dukaan is the online shop backend you build through the guide.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"strings"
)

// The catalog file is built into the program (Topic 51 explains embed),
// so `go run ./cmd/dukaan` works from any folder.
//
//go:embed catalog.csv
var catalogCSV string

func main() {
	fmt.Println(welcome())

	items, err := parseCatalog(strings.NewReader(catalogCSV))
	if err != nil {
		log.Fatal(err)
	}
	if err := sortEntries(items, "price"); err != nil {
		log.Fatal(err)
	}
	for _, it := range items {
		fmt.Printf("%-8s %-18s %10s  (%d in stock)\n", it.sku, it.name, formatINR(it.price), it.stock)
	}
}
