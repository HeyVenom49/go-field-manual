// Pre-allocating when you know the size, and the slices package helpers.
package main

import (
	"fmt"
	"slices"
)

type Row struct {
	ID    int
	Email string
}

func fetchRows(n int) []Row {
	rows := make([]Row, 0, n) // one allocation instead of ~log2(n) grow-and-copy steps
	for i := range n {
		rows = append(rows, Row{ID: i + 1, Email: fmt.Sprintf("user%d@x.io", i+1)})
	}
	return rows
}

// chunk splits work into batches, e.g. inserting 500 rows per SQL statement.
func chunk[T any](items []T, size int) [][]T {
	var out [][]T
	for size < len(items) {
		items, out = items[size:], append(out, items[:size:size])
	}
	return append(out, items)
}

func main() {
	rows := fetchRows(7)
	for i, batch := range chunk(rows, 3) {
		fmt.Printf("batch %d: %d rows, first id %d\n", i, len(batch), batch[0].ID)
	}

	ids := []int{42, 7, 19, 7}
	slices.Sort(ids)
	fmt.Println("sorted:", ids, "| contains 19:", slices.Contains(ids, 19))
	ids = slices.Compact(ids) // remove consecutive duplicates
	fmt.Println("compact:", ids, "| index of 42:", slices.Index(ids, 42))
	ids = slices.Insert(ids, 1, 10)
	ids = slices.Delete(ids, 0, 1)
	fmt.Println("insert/delete:", ids)
}
