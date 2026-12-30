// Arrays have a fixed length that is part of their type, and they are values (copied).
package main

import "fmt"

func main() {
	var hours [7]int // seven zeros
	hours[0] = 8
	week := [...]string{"Mon", "Tue", "Wed"} // ... lets the compiler count: [3]string

	copyOfHours := hours // copies all 7 ints
	copyOfHours[0] = 99
	fmt.Println("original:", hours[0], "copy:", copyOfHours[0])
	fmt.Println(len(week), week)

	// [3]int and [4]int are different types:
	// var a [3]int = [4]int{} // compile error

	// Arrays of comparable elements are comparable
	fmt.Println([2]int{1, 2} == [2]int{1, 2})
}
