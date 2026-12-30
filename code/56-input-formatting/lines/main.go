// Reading whole lines: bufio.Scanner for most programs, bufio.Reader when you
// need the line ending or very long lines. strings.Reader stands in for
// os.Stdin so the output is repeatable.
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

const input = "New York\r\n  spaced out  \n\nlast line without newline"

func main() {
	fmt.Println("-- bufio.Scanner (lines)")
	sc := bufio.NewScanner(strings.NewReader(input)) // os.Stdin in a real program
	for i := 1; sc.Scan(); i++ {
		fmt.Printf("%d: %q\n", i, sc.Text()) // \n and \r\n are stripped
	}
	if err := sc.Err(); err != nil { // always check: Scan returns false on errors too
		fmt.Println("error:", err)
	}

	fmt.Println("-- bufio.Scanner (words)")
	sc = bufio.NewScanner(strings.NewReader("go is  fun\nreally"))
	sc.Split(bufio.ScanWords)
	var words []string
	for sc.Scan() {
		words = append(words, sc.Text())
	}
	fmt.Printf("%q\n", words)

	fmt.Println("-- bufio.Reader.ReadString")
	r := bufio.NewReader(strings.NewReader(input))
	for {
		line, err := r.ReadString('\n') // keeps the delimiter
		if line != "" {
			fmt.Printf("%q -> trimmed %q\n", line, strings.TrimRight(line, "\r\n"))
		}
		if err == io.EOF {
			break // the last line may arrive together with io.EOF
		}
	}

	fmt.Println("-- a line longer than the Scanner's 64 KiB default")
	long := strings.Repeat("x", 70_000)
	sc = bufio.NewScanner(strings.NewReader(long))
	for sc.Scan() {
	}
	fmt.Println("default buffer:", sc.Err())
	sc = bufio.NewScanner(strings.NewReader(long))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024) // allow lines up to 1 MiB
	for sc.Scan() {
		fmt.Println("with Buffer(...): read", len(sc.Text()), "bytes")
	}
}
