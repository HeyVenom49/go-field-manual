package main

import (
	"fmt"

	"goguide/02-program-structure/visibility/store"
)

func main() {
	s := store.New("warehouse-1")
	s.Add("SKU-42", 3)
	s.Add("SKU-42", 2)
	fmt.Println(s.Name, "has", s.Count("SKU-42"), "of SKU-42")

	// s.items["SKU-42"] = 100 // compile error: s.items undefined (cannot refer to unexported field)
	// s.audit("x")            // compile error: s.audit undefined (cannot refer to unexported method)
}
