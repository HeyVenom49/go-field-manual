// defer runs at FUNCTION end, not at the end of a loop iteration.
package main

import "fmt"

var openFiles = 0

type File struct{ name string }

func openFile(name string) *File { openFiles++; return &File{name} }
func (f *File) Close()           { openFiles-- }

func leaky(names []string) {
	for _, n := range names {
		f := openFile(n)
		defer f.Close() // every file stays open until leaky returns
	}
	fmt.Println("leaky: files open at end of loop:", openFiles)
}

func processOne(name string) {
	f := openFile(name)
	defer f.Close() // closes when processOne returns, once per file
}

func fixed(names []string) {
	for _, n := range names {
		processOne(n)
	}
	fmt.Println("fixed: files open at end of loop:", openFiles)
}

func main() {
	names := []string{"a.csv", "b.csv", "c.csv", "d.csv"}
	leaky(names)
	fmt.Println("after leaky returns:", openFiles)
	fixed(names)
}
