// regexp: Go's regular expressions (RE2 syntax). Compile once at package
// level with MustCompile; reuse the *Regexp everywhere (it's concurrency-safe).
package main

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	orderID = regexp.MustCompile(`ORD-(\d{4})-(\d+)`)
	email   = regexp.MustCompile(`(?i)\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b`)
	dateRe  = regexp.MustCompile(`(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})`)
	spaces  = regexp.MustCompile(`\s+`)
)

func main() {
	text := "Refund ORD-2026-0042 and ORD-2025-7, contact Asha@Example.com or ops@shop.in."

	fmt.Println(orderID.MatchString(text))
	fmt.Println(orderID.FindString(text))
	fmt.Printf("%q\n", orderID.FindAllString(text, -1)) // -1 = all matches
	m := orderID.FindStringSubmatch(text)               // [whole, group1, group2]
	fmt.Printf("%q year=%s number=%s\n", m, m[1], m[2])
	fmt.Printf("%q\n", email.FindAllString(text, -1))

	// Named groups.
	d := dateRe.FindStringSubmatch("shipped on 2026-12-29")
	fmt.Println(d[dateRe.SubexpIndex("day")], d[dateRe.SubexpIndex("month")], d[dateRe.SubexpIndex("year")])

	// Replace with group references: $1, or ${name}.
	fmt.Println(dateRe.ReplaceAllString("due 2026-12-29", "${day}/${month}/${year}"))
	fmt.Println(orderID.ReplaceAllString(text, "ORD-****-$2"))
	fmt.Println(spaces.ReplaceAllString("  too    many   spaces ", " "))
	fmt.Println(regexp.QuoteMeta("1.5+2=3.5?")) // escape user input before putting it in a pattern

	// A bad pattern: Compile returns an error; MustCompile would panic.
	_, err := regexp.Compile(`(unclosed`)
	fmt.Println(err)
	_, err = regexp.Compile(`(\w+)\s\1`) // backreferences aren't supported in RE2
	fmt.Println(err)

	// Often you don't need a regexp at all.
	fmt.Println(strings.HasPrefix("ORD-2026-0042", "ORD-"), strings.Contains(text, "Refund"))
}
