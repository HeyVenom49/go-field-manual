// encoding/json only sees exported (capitalized) fields. Unexported fields
// are silently skipped in both directions, with no error.
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type User struct {
	Name     string `json:"name"`
	email    string // unexported: invisible to json
	Password string `json:"-"`              // exported but explicitly excluded
	Nick     string `json:"nick,omitempty"` // left out when empty
	Age      int    `json:"age,string"`     // encoded as a JSON string
}

func main() {
	u := User{Name: "Asha", email: "a@example.com", Password: "secret", Age: 30}
	b, _ := json.Marshal(u)
	fmt.Println("marshal:  ", string(b))

	var back User
	err := json.Unmarshal([]byte(`{"name":"Ravi","email":"r@example.com","age":"41","extra":1}`), &back)
	fmt.Printf("unmarshal: %+v err=%v\n", back, err)
	fmt.Println("(email and the unknown field were ignored silently; use a Decoder with DisallowUnknownFields to reject unknown ones)")

	// Numbers in interface{} become float64.
	var anyv map[string]any
	json.Unmarshal([]byte(`{"id": 12345678901234567}`), &anyv)
	fmt.Printf("id as any: %T %v (precision lost past 2^53)\n", anyv["id"], anyv["id"])

	// time.Time compares with ==, including location and monotonic clock:
	// use Equal.
	t1 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	t2 := t1.In(time.FixedZone("IST", 5*3600+1800))
	fmt.Println("same instant: == ", t1 == t2, " Equal:", t1.Equal(t2))
}
