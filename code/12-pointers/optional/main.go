// Pointers express "optional": nil means "not provided", distinct from the zero value.
package main

import (
	"encoding/json"
	"fmt"
)

// UpdateProduct is a PATCH request body: only fields that were sent should change.
type UpdateProduct struct {
	Name  *string `json:"name"`
	Price *int    `json:"price"`
	Stock *int    `json:"stock"`
}

type Product struct {
	Name         string
	Price, Stock int
}

func apply(p *Product, u UpdateProduct) {
	if u.Name != nil {
		p.Name = *u.Name
	}
	if u.Price != nil {
		p.Price = *u.Price
	}
	if u.Stock != nil {
		p.Stock = *u.Stock // a sent 0 is applied; a missing field is not
	}
}

func main() {
	p := Product{Name: "Mug", Price: 499, Stock: 12}

	var u UpdateProduct
	_ = json.Unmarshal([]byte(`{"stock": 0}`), &u)
	fmt.Println("name sent?", u.Name != nil, "| stock sent?", u.Stock != nil)

	apply(&p, u)
	fmt.Printf("%+v\n", p)
}
