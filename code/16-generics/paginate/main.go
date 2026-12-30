// Generic response envelopes keep API handlers type-safe.
package main

import (
	"encoding/json"
	"fmt"
)

type Page[T any] struct {
	Items   []T  `json:"items"`
	Page    int  `json:"page"`
	PerPage int  `json:"per_page"`
	Total   int  `json:"total"`
	HasNext bool `json:"has_next"`
}

func Paginate[T any](all []T, page, perPage int) Page[T] {
	start := min((page-1)*perPage, len(all))
	end := min(start+perPage, len(all))
	return Page[T]{
		Items:   all[start:end],
		Page:    page,
		PerPage: perPage,
		Total:   len(all),
		HasNext: end < len(all),
	}
}

type Product struct {
	SKU   string `json:"sku"`
	Price int    `json:"price"`
}

// An alias for an instantiated generic type
type ProductPage = Page[Product]

// A parameterized (generic) alias, Go 1.24+
type Set[T comparable] = map[T]struct{}

func main() {
	products := []Product{{"MUG", 499}, {"TEE", 799}, {"CAP", 299}, {"PEN", 15}, {"BAG", 1299}}

	var p ProductPage = Paginate(products, 2, 2)
	out, _ := json.Marshal(p)
	fmt.Println(string(out))

	last := Paginate([]string{"a", "b", "c"}, 2, 2)
	fmt.Printf("%v has_next=%v\n", last.Items, last.HasNext)

	tags := Set[string]{"go": {}, "api": {}}
	fmt.Println("tags:", len(tags))
}
