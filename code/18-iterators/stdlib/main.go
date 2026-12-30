// The slices and maps packages produce and consume iterators.
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type Product struct {
	SKU   string
	Price int
}

func main() {
	stock := map[string]int{"tee": 4, "mug": 12, "cap": 0, "bag": 7}

	// maps.Keys returns an iter.Seq; slices.Sorted collects and sorts it
	fmt.Println("skus:", slices.Sorted(maps.Keys(stock)))

	for i, v := range slices.All([]string{"a", "b"}) { // iter.Seq2[int, string]
		fmt.Print(i, "=", v, " ")
	}
	fmt.Println()

	for _, v := range slices.Backward([]int{1, 2, 3}) { // Seq2: index, value from the end
		fmt.Print(v, " ")
	}
	fmt.Println()

	products := []Product{{"MUG", 499}, {"TEE", 799}, {"CAP", 299}}
	slices.SortFunc(products, func(a, b Product) int { return cmp.Compare(a.Price, b.Price) })
	fmt.Println("by price:", products)

	i, found := slices.BinarySearchFunc(products, 499, func(p Product, price int) int {
		return cmp.Compare(p.Price, price)
	})
	fmt.Println("499 at index", i, found)

	fmt.Println(slices.Contains([]string{"go", "sql"}, "go"), slices.Index([]int{5, 7, 9}, 9))
	fmt.Println("max price:", slices.MaxFunc(products, func(a, b Product) int { return cmp.Compare(a.Price, b.Price) }).SKU)

	inStock := maps.Collect(func(yield func(string, int) bool) {
		for k, v := range maps.All(stock) {
			if v > 0 && !yield(k, v) {
				return
			}
		}
	})
	fmt.Println("in stock:", len(inStock), "products")
}
