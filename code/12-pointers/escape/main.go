// Returning a pointer to a local variable is safe in Go: the compiler moves it to the heap.
// See the decision with: go build -gcflags=-m ./12-pointers/escape
package main

import "fmt"

type Session struct {
	UserID int
	Token  string
}

func newSession(userID int) *Session {
	s := Session{UserID: userID, Token: fmt.Sprintf("tok_%d", userID)}
	return &s // s "escapes to heap": it outlives this function call
}

func main() {
	s := newSession(42)
	fmt.Println(s.UserID, s.Token)
}
