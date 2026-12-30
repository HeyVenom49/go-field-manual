// A slice is a small header: pointer to an array, length, capacity.
// append grows the backing array when capacity runs out.
package main

import "fmt"

func main() {
	s := make([]int, 3, 5) // len 3, cap 5: [0 0 0] with room for 2 more
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)

	s = append(s, 1, 2) // fits in capacity: same backing array
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)

	s = append(s, 3) // no room: allocate a bigger array, copy, then append
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)

	// Watch capacity grow as we append one at a time
	var ids []int
	last := -1
	for i := range 2000 {
		ids = append(ids, i)
		if cap(ids) != last {
			fmt.Print(cap(ids), " ")
			last = cap(ids)
		}
	}
	fmt.Println("<- capacities")
}
