// encoding/json/v2 (public in Go 1.27) changes several defaults. Same input,
// both packages, compared.
package main

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"errors"
	"fmt"
)

type Order struct {
	ID    string
	Items []string
	Meta  map[string]string
}

func main() {
	v1, _ := jsonv1.Marshal(Order{ID: "A1"})
	v2, _ := json.Marshal(Order{ID: "A1"})
	fmt.Println("nil slice/map  v1:", string(v1))
	fmt.Println("               v2:", string(v2))

	var a, b Order
	jsonv1.Unmarshal([]byte(`{"id":"lower"}`), &a)
	json.Unmarshal([]byte(`{"id":"lower"}`), &b)
	fmt.Printf("name matching  v1: %q (case-insensitive)\n", a.ID)
	fmt.Printf("               v2: %q (exact match only)\n", b.ID)

	dup := []byte(`{"ID":"1","ID":"2"}`)
	fmt.Println("duplicate key  v1:", jsonv1.Unmarshal(dup, &a))
	fmt.Println("               v2:", json.Unmarshal(dup, &b))

	// Options switch individual behaviors on or off. Check errors with
	// errors.Is/As, never by text: v2 deliberately varies its message wording
	// ("cannot" or "unable to") so code can't depend on it.
	strict := json.Unmarshal([]byte(`{"ID":"1","extra":true}`), &b, json.RejectUnknownMembers(true))
	var semErr *json.SemanticError
	if errors.As(strict, &semErr) {
		fmt.Println("RejectUnknownMembers: unknown name?", errors.Is(strict, json.ErrUnknownName), "at", semErr.JSONPointer)
	}
}
