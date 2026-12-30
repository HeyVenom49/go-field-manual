// A string is a read-only sequence of bytes, usually UTF-8 text.
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo 世"

	fmt.Println("len (bytes):", len(s))                           // 10: é is 2 bytes, 世 is 3
	fmt.Println("runes (characters):", utf8.RuneCountInString(s)) // 7

	fmt.Println("s[1] is a byte:", s[1], fmt.Sprintf("%#x", s[1])) // not 'é'!
	fmt.Printf("bytes: % x\n", []byte(s))

	// range decodes UTF-8: i is the byte offset, r is the rune
	for i, r := range s {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	runes := []rune(s) // converts to code points (allocates)
	fmt.Println("3rd character:", string(runes[2]), "| rune value:", runes[6])

	// s[0] = 'H' // compile error: cannot assign to s[0] (strings are immutable)
	b := []byte(s) // a mutable copy
	b[0] = 'H'
	fmt.Println(string(b), "| original unchanged:", s)
}
