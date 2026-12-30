// Strings are UTF-8 bytes. len counts bytes, s[i] is a byte, and range
// decodes runes (Unicode code points) with byte offsets.
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"
	fmt.Println("len (bytes):", len(s), " runes:", utf8.RuneCountInString(s))
	fmt.Printf("s[1] is a byte: %d (%q), not 'é'\n", s[1], s[1])

	for i, r := range s {
		if r > 127 {
			fmt.Printf("  byte offset %d: %q (%d bytes)\n", i, r, utf8.RuneLen(r))
		}
	}

	// Reversing by bytes corrupts multi-byte characters; reverse runes.
	b := []byte("añb")
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	r := []rune("añb")
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	fmt.Printf("byte reverse: %q (valid UTF-8: %v); rune reverse: %q\n", b, utf8.Valid(b), string(r))

	// Converting an int to string gives a character, not digits (vet warns).
	n := 65
	fmt.Println("string(rune(65)) =", string(rune(n)), "; strconv-style =", fmt.Sprint(n))

	// Strings are immutable; build with strings.Builder.
	var sb strings.Builder
	for range 3 {
		sb.WriteString("go")
	}
	fmt.Println(sb.String(), strings.EqualFold("Go", "GO"))
}
