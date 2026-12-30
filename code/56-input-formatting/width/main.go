// Width, precision and flags: lining up columns in CLI output and reports.
package main

import (
	"fmt"
	"os"
)

type line struct {
	item  string
	qty   int
	price float64
}

func main() {
	fmt.Printf("[%5d]  [%-5d]  [%05d]  [%+d]\n", 42, 42, 42, 42) // width 5, left-align, zero-pad, always sign
	fmt.Printf("[%8.2f]  [%-8.2f]  [%.0f]\n", 3.14159, 3.14159, 2.5)
	fmt.Printf("[%10s]  [%-10s]  [%.3s]\n", "go", "go", "gopher") // %.3s cuts to 3 characters
	fmt.Printf("[%*d]\n", 6, 7)                                   // width from an argument

	lines := []line{{"Espresso", 2, 2.80}, {"Croissant", 1, 3.25}, {"Orange juice", 3, 4.10}}
	fmt.Println()
	fmt.Printf("%-14s %3s %8s\n", "ITEM", "QTY", "TOTAL")
	var sum float64
	for _, l := range lines {
		t := float64(l.qty) * l.price
		sum += t
		fmt.Printf("%-14s %3d %8.2f\n", l.item, l.qty, t)
	}
	fmt.Printf("%-14s %3s %8.2f\n", "TOTAL", "", sum)

	// The three families: Print to stdout, Sprint to a string, Fprint to any io.Writer.
	label := fmt.Sprintf("order-%04d", 7)
	fmt.Fprintln(os.Stdout, "\nSprintf built:", label)
	// fmt.Fprintln(os.Stderr, "error: ...") is how CLIs print errors.
	fmt.Print("Print ", "adds spaces only between ", 1, 2, " non-strings\n")
	fmt.Println("Println", "always", "adds", "spaces", 1, 2)
}
