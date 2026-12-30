// strconv converts between strings and numbers or booleans, with real errors
// instead of silently returning zero.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println(n, err)
	_, err = strconv.Atoi("42abc")
	fmt.Println(err)

	// ParseInt(s, base, bitSize): base 0 reads prefixes like 0x and 0b.
	for _, s := range []string{"ff", "0xff", "0b1010", "-128", "300"} {
		v, err := strconv.ParseInt(s, 0, 8)
		if s == "ff" {
			v, err = strconv.ParseInt(s, 16, 64)
		}
		fmt.Printf("%-7s -> %d %v\n", s, v, err)
	}

	// The error is a *strconv.NumError you can inspect.
	_, err = strconv.ParseInt("99999999999999999999", 10, 64)
	var ne *strconv.NumError
	if errors.As(err, &ne) {
		fmt.Println("func:", ne.Func, "| input:", ne.Num, "| range error:", errors.Is(err, strconv.ErrRange))
	}

	f, _ := strconv.ParseFloat("3.14159", 64)
	b, _ := strconv.ParseBool("true")
	_, errB := strconv.ParseBool("yes") // only 1 t T TRUE true True and their false forms
	fmt.Println(f, b, errB)

	// Numbers to strings.
	fmt.Println(strconv.Itoa(-7), strconv.FormatInt(255, 2), strconv.FormatInt(255, 16),
		strconv.FormatFloat(1.5, 'f', 2, 64), strconv.FormatBool(false))

	// The classic mistake: string(65) is a rune conversion, not "65".
	fmt.Println(string(rune(65)), strconv.Itoa(65))

	// Quote shows exactly what's in a string; Unquote reverses it.
	q := strconv.Quote("tab\there \"quoted\" ✓")
	u, _ := strconv.Unquote(q)
	fmt.Println(q, "->", u)

	// Append* writes into a byte slice without allocating a new string each time.
	buf := []byte("id=")
	buf = strconv.AppendInt(buf, 1042, 10)
	fmt.Println(string(buf))
}
