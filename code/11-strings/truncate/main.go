// Cutting a string by bytes can split a character in half. Cut by runes instead.
package main

import (
	"fmt"
	"unicode/utf8"
)

// truncateBytes is the buggy version: it may cut through a multi-byte character.
func truncateBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// truncateRunes keeps at most n characters and never produces invalid UTF-8.
func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	count := 0
	for i := range s { // i walks over the byte offset of each rune
		if count == n {
			return s[:i] + "…"
		}
		count++
	}
	return s
}

func main() {
	name := "Zoë Ångström"
	bad := truncateBytes(name, 3)
	fmt.Printf("bytes: %q valid UTF-8? %v\n", bad, utf8.ValidString(bad))

	good := truncateRunes(name, 3)
	fmt.Printf("runes: %q valid UTF-8? %v\n", good, utf8.ValidString(good))

	fmt.Println(truncateRunes("Hi", 10))
}
