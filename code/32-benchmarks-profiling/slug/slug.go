// Package slug turns product names into URL slugs: "Blue Shirt (XL)!" → "blue-shirt-xl".
// Two versions: a slow first draft and an optimized one, compared by benchmarks.
package slug

import (
	"regexp"
	"strings"
)

// Naive is the first draft: it compiles a regexp on every call and builds the
// result with repeated string concatenation.
func Naive(s string) string {
	re := regexp.MustCompile(`[^a-z0-9]+`) // recompiled every call!
	out := ""
	for _, part := range re.Split(strings.ToLower(s), -1) {
		if part == "" {
			continue
		}
		if out != "" {
			out += "-"
		}
		out += part
	}
	return out
}

// Fast walks the bytes once and writes into a pre-sized strings.Builder.
func Fast(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	dash := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if ('a' <= c && c <= 'z') || ('0' <= c && c <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteByte(c)
			dash = false
		} else {
			dash = true
		}
	}
	return b.String()
}
