// unicode classifies runes; strings.Fields and FieldsFunc split on them.
package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	for _, r := range "a Z 9 ٣ é _ ✓" {
		if r == ' ' {
			continue
		}
		fmt.Printf("%q letter=%-5t digit=%-5t upper=%-5t punct=%t\n",
			r, unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsUpper(r), unicode.IsPunct(r))
	}

	s := "  Go,is fun!  Really?\tYes "
	fmt.Printf("%q\n", strings.Fields(s)) // split on any whitespace
	words := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) })
	fmt.Printf("%q\n", words) // split on anything that isn't a letter

	// Count letters per kind in one pass.
	var letters, digits, spaces int
	for _, r := range "Room 42, floor 3" {
		switch {
		case unicode.IsLetter(r):
			letters++
		case unicode.IsDigit(r):
			digits++
		case unicode.IsSpace(r):
			spaces++
		}
	}
	fmt.Println(letters, digits, spaces)

	// Case conversion is rune-aware; ToTitle and EqualFold handle more than ASCII.
	fmt.Println(strings.ToUpper("straße"), strings.EqualFold("Go", "GO"), unicode.ToUpper('é') == 'É')

	// Invalid UTF-8 (from a broken file or a byte slice) can be detected and repaired.
	bad := "ok\xffok"
	fmt.Println(utf8.ValidString(bad), strings.ToValidUTF8(bad, "?"))
}
