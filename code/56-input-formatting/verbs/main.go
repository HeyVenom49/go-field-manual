// The fmt verbs you'll use every day, each printed with its real output.
package main

import "fmt"

type Order struct {
	ID    int
	Item  string
	Price float64
	Paid  bool
}

func main() {
	o := Order{ID: 42, Item: "coffee", Price: 3.5, Paid: true}

	fmt.Println("-- general")
	fmt.Printf("%%v   %v\n", o)  // default format
	fmt.Printf("%%+v  %+v\n", o) // with field names: best for logs and debugging
	fmt.Printf("%%#v  %#v\n", o) // Go syntax: paste it back into code
	fmt.Printf("%%T   %T\n", o)  // the type
	fmt.Printf("%%%%   %%\n")    // a literal percent sign

	fmt.Println("-- integers")
	n := 255
	fmt.Printf("%%d %d   %%b %b   %%o %o   %%x %x   %%X %X\n", n, n, n, n, n)
	fmt.Printf("%%c %c   %%q %q   %%U %U\n", 'G', 'G', 'G') // a rune as a character, quoted, Unicode

	fmt.Println("-- floats")
	f := 1234.5678
	fmt.Printf("%%f %f   %%.2f %.2f   %%e %e   %%g %g\n", f, f, f, f)

	fmt.Println("-- strings and bools")
	s := "say \"hi\"\n"
	fmt.Printf("%%s %s", s)      // as is (the \n is printed)
	fmt.Printf("%%q %q\n", s)    // quoted and escaped: shows hidden characters
	fmt.Printf("%%x %x\n", "Go") // hex bytes
	fmt.Printf("%%t %t\n", o.Paid)

	fmt.Println("-- slices, maps, pointers to structs, nil")
	fmt.Printf("%v  %q\n", []string{"a", "b"}, []string{"a", "b"})
	fmt.Printf("%v\n", map[string]int{"b": 2, "a": 1}) // maps print with sorted keys
	fmt.Printf("%v\n", &o)                             // &{...}: fmt follows the pointer
	var err error
	fmt.Printf("%v\n", err)

	fmt.Println("-- mistakes fmt reports instead of crashing")
	// The formats are variables here so go vet doesn't stop the build;
	// written as literals, vet flags every one (see the vet output below).
	wrongType, missing, extra := "%d\n", "%d %d\n", "%d\n"
	fmt.Printf(wrongType, "seven")
	fmt.Printf(missing, 1)
	fmt.Printf(extra, 1, 2)
	fmt.Println() // EXTRA is appended after the format, past its newline
}
