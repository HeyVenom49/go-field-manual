// The strings and strconv packages cover most everyday text work.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	header := "  Bearer abc.def.ghi  "
	h := strings.TrimSpace(header)
	if token, ok := strings.CutPrefix(h, "Bearer "); ok {
		fmt.Println("token:", token, "| parts:", strings.Split(token, "."))
	}

	email := "Asha@Example.COM"
	fmt.Println(strings.ToLower(email), strings.EqualFold(email, "asha@example.com"))

	user, domain, _ := strings.Cut(email, "@")
	fmt.Println("user:", user, "domain:", domain)

	fmt.Println(strings.Fields("  many   spaces here "))
	fmt.Println(strings.Contains("order_shipped", "ship"), strings.HasSuffix("report.csv", ".csv"))
	fmt.Println(strings.ReplaceAll("a-b-c", "-", "_"), strings.Repeat("=", 10))

	n, err := strconv.ParseInt("ff", 16, 64)
	fmt.Println(n, err, strconv.Quote("say \"hi\"\n"), strconv.FormatBool(true))
	fmt.Printf("%q %v %x %08.3f %-6s| %6s|\n", "go", []string{"a"}, "hi", 3.14159, "left", "right")
}
