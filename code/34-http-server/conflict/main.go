// Two patterns that match some of the same requests, where neither is more
// specific, conflict. ServeMux refuses them at registration time (it panics),
// so ambiguous routing can't reach production.
package main

import (
	"fmt"
	"net/http"
	"regexp"
)

// The real message also says where each pattern was registered (an absolute
// file path); that part is trimmed so the output is the same on any machine.
var registeredAt = regexp.MustCompile(` \(registered at [^)]*\)`)

func main() {
	ok := func(http.ResponseWriter, *http.Request) {}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", ok)
	mux.HandleFunc("GET /users/me", ok) // fine: a literal is more specific than a wildcard
	fmt.Println("registered /users/{id} and /users/me")

	defer func() { fmt.Println("panic:", registeredAt.ReplaceAllString(fmt.Sprint(recover()), "")) }()
	mux.HandleFunc("GET /users/{id}/orders", ok)
	mux.HandleFunc("GET /{kind}/me/orders", ok) // /users/me/orders matches both
}
