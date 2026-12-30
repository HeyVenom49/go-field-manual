// Reading typed values with fmt.Scan and friends. A strings.Reader stands in
// for the keyboard so the output is repeatable; in a real program read from
// os.Stdin instead (fmt.Scan itself reads os.Stdin).
package main

import (
	"fmt"
	"strings"
)

func main() {
	// Fscan reads space- or newline-separated values into pointers.
	in := strings.NewReader("Asha 31\n4.5\n")
	var name string
	var age int
	var rating float64
	n, err := fmt.Fscan(in, &name, &age, &rating) // newlines count as spaces
	fmt.Println(n, err, name, age, rating)

	// Fscanln stops at the end of the line: fewer values than pointers is an error.
	in = strings.NewReader("Ravi\n28\n")
	n, err = fmt.Fscanln(in, &name, &age)
	fmt.Println(n, err)

	// A value that doesn't parse: the error says what went wrong.
	in = strings.NewReader("Zoe thirty\n")
	n, err = fmt.Fscan(in, &name, &age)
	fmt.Println(n, err)

	// Sscanf parses a string with a format, like a tiny parser.
	var w, h int
	n, err = fmt.Sscanf("1920x1080", "%dx%d", &w, &h)
	fmt.Println(n, err, w, h)

	// Scan reads words, not lines: "New York" becomes two values.
	in = strings.NewReader("New York\n")
	var city string
	fmt.Fscan(in, &city)
	fmt.Printf("city=%q (the rest of the line is still unread)\n", city)
}
