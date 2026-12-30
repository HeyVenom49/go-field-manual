// A type definition creates a NEW type; an alias is just another name.
package main

import "fmt"

type UserID int64  // definition: distinct type with int64 underneath
type OrderID int64 // another distinct type

type Cents = int64 // alias: Cents and int64 are the SAME type

func findUser(id UserID) string { return fmt.Sprintf("user-%d", id) }

func main() {
	uid := UserID(7)
	oid := OrderID(7)

	fmt.Println(findUser(uid))
	// fmt.Println(findUser(oid)) // compile error: cannot use oid (OrderID) as UserID
	fmt.Println(findUser(UserID(oid))) // explicit conversion is allowed

	var price Cents = 4999
	var raw int64 = price // no conversion needed: alias
	fmt.Printf("%T %T %d\n", uid, price, raw)
}
