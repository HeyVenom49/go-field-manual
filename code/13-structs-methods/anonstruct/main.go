// Anonymous structs: a struct type written inline, without a name.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Point struct{ X, Y int }

func main() {
	// 1. Table-driven tests (Topic 31) use a slice of anonymous structs.
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"lower", "go", "GO"},
		{"mixed", "Go Lang", "GO LANG"},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		got := strings.ToUpper(tc.in)
		fmt.Printf("%-6s ok=%t\n", tc.name, got == tc.want)
	}

	// 2. One-off JSON shapes: a response body used in exactly one handler.
	body, _ := json.Marshal(struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}{"ok", 3})
	fmt.Println(string(body))

	var req struct {
		Email string `json:"email"`
	}
	_ = json.Unmarshal([]byte(`{"email":"a@b.in","ignored":true}`), &req)
	fmt.Println(req.Email)

	// 3. A single grouped value, such as configuration.
	cfg := struct {
		Addr    string
		Retries int
	}{Addr: ":8080", Retries: 3}
	fmt.Printf("%+v\n", cfg)

	// 4. Identity rules: anonymous struct types with the same fields, tags
	// and order are the same type, so values compare and assign directly.
	a := struct{ X, Y int }{1, 2}
	b := struct{ X, Y int }{1, 2}
	fmt.Println(a == b)

	// A named type is assignable from an identical anonymous struct, because
	// one side has no name.
	var p Point = a
	fmt.Println(p)
}
