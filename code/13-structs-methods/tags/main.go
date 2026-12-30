// Struct tags are metadata that packages like encoding/json read at run time.
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type UserResponse struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Nickname  string    `json:"nickname,omitempty"`  // dropped when ""
	DeletedAt time.Time `json:"deleted_at,omitzero"` // dropped when zero (Go 1.24+)
	Password  string    `json:"-"`                   // never serialized
	isAdmin   bool      // unexported: invisible to encoding/json
}

func main() {
	u := UserResponse{ID: 7, Email: "asha@x.io", Password: "s3cret", isAdmin: true}
	out, _ := json.Marshal(u)
	fmt.Println(string(out))

	var in UserResponse
	err := json.Unmarshal([]byte(`{"id":8,"email":"ravi@x.io","nickname":"rv","password":"hack"}`), &in)
	fmt.Printf("%+v err=%v\n", in, err)
}
