// A real use of integer math: computing pages for an API response.
package main

import "fmt"

func totalPages(totalItems, pageSize int) int {
	// ceiling division without floats
	return (totalItems + pageSize - 1) / pageSize
}

func offset(page, pageSize int) int { return (page - 1) * pageSize }

func main() {
	for _, n := range []int{0, 1, 20, 21, 95} {
		fmt.Printf("%3d items, 20 per page -> %d pages\n", n, totalPages(n, 20))
	}
	fmt.Println("page 3 starts at offset", offset(3, 20)) // SQL: LIMIT 20 OFFSET 40
}
