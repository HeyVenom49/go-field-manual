// Passing a pointer lets a function change the caller's struct.
package main

import (
	"fmt"
	"strings"
)

type User struct {
	ID    int
	Email string
	Tags  []string
}

// normalizeCopy gets a copy: changes are lost unless returned.
func normalizeCopy(u User) User {
	u.Email = strings.ToLower(u.Email)
	return u
}

// normalize gets a pointer: it changes the caller's User in place.
func normalize(u *User) {
	u.Email = strings.ToLower(u.Email) // shorthand for (*u).Email
}

func main() {
	u := User{ID: 1, Email: "Asha@Example.COM"}

	normalizeCopy(u) // result ignored
	fmt.Println("after normalizeCopy (ignored):", u.Email)

	u = normalizeCopy(u) // value style: return and reassign
	fmt.Println("after u = normalizeCopy(u):   ", u.Email)

	u.Email = "Ravi@Example.COM"
	normalize(&u) // pointer style: modify in place
	fmt.Println("after normalize(&u):          ", u.Email)

	// &T{...} creates a value and returns its address in one step
	admin := &User{ID: 2, Email: "ADMIN@X.IO"}
	normalize(admin)
	fmt.Println("admin:", admin.Email)
}
