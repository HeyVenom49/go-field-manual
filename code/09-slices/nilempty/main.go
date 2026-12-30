// nil slice vs empty slice: both have len 0, but JSON encodes them differently.
package main

import (
	"encoding/json"
	"fmt"
)

type Response struct {
	Items []string `json:"items"`
}

func main() {
	var nilSlice []string     // nil: no backing array
	emptySlice := []string{}  // empty: non-nil, zero length
	made := make([]string, 0) // also empty, non-nil

	fmt.Println(len(nilSlice), nilSlice == nil, len(emptySlice), emptySlice == nil, made == nil)

	a, _ := json.Marshal(Response{Items: nilSlice})
	b, _ := json.Marshal(Response{Items: emptySlice})
	fmt.Println(string(a)) // frontends may crash on null.map(...)
	fmt.Println(string(b))

	// Both are safe to range over, append to and take len of
	nilSlice = append(nilSlice, "ok")
	fmt.Println(nilSlice)
}
