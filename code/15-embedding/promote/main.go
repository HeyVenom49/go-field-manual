// Embedding a struct promotes its fields and methods to the outer type.
package main

import (
	"fmt"
	"time"
)

type BaseModel struct {
	ID        int
	CreatedAt time.Time
}

func (b BaseModel) Age(now time.Time) time.Duration { return now.Sub(b.CreatedAt) }

type User struct {
	BaseModel // embedded: no field name, just the type
	Email     string
}

type Order struct {
	BaseModel
	TotalCents int
}

func main() {
	created := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

	u := User{BaseModel: BaseModel{ID: 7, CreatedAt: created}, Email: "asha@x.io"}
	o := Order{BaseModel: BaseModel{ID: 1001, CreatedAt: now}, TotalCents: 49900}

	fmt.Println(u.ID, u.Email)           // promoted field: same as u.BaseModel.ID
	fmt.Println("user age:", u.Age(now)) // promoted method
	fmt.Println("order id:", o.ID, "age:", o.Age(now))

	// The embedded value is still there under its type name
	fmt.Printf("%+v\n", u.BaseModel)
}
