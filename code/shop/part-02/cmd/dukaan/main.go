// Command dukaan is the online shop backend you build through the guide.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"strings"

	"github.com/you/dukaan/catalog"
)

// The catalog file is built into the program (Topic 51 explains embed).
//
//go:embed catalog.csv
var catalogCSV string

func main() {
	fmt.Println(welcome())

	items, err := catalog.ParseCSV(strings.NewReader(catalogCSV))
	if err != nil {
		log.Fatal(err)
	}
	if err := catalog.SortBy(items, "price"); err != nil {
		log.Fatal(err)
	}
	for _, p := range items {
		fmt.Printf("%-8s %-18s %10s  (%d in stock)\n", p.SKU, p.Name, p.Price, p.Stock)
	}
}
