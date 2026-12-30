// Go has no set type: use map[T]struct{} (the empty struct takes zero bytes).
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	seen := map[string]struct{}{}
	events := []string{"evt_1", "evt_2", "evt_1", "evt_3", "evt_2"}

	for _, id := range events {
		if _, dup := seen[id]; dup {
			fmt.Println("skip duplicate webhook", id)
			continue
		}
		seen[id] = struct{}{}
		fmt.Println("process", id)
	}

	fmt.Println("unique:", slices.Sorted(maps.Keys(seen)))

	backup := maps.Clone(seen) // shallow copy
	clear(seen)                // remove every entry (Go 1.21+)
	fmt.Println("after clear:", len(seen), "backup:", len(backup))
}
