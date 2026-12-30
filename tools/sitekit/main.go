// Command sitekit validates the Go guide site and builds its search index.
//
//	go run ./sitekit check -root ..   # validate pages, links, code and outputs
//	go run ./sitekit embed -root ..   # copy code files + real output into pages
//	go run ./sitekit index -root ..   # regenerate assets/js/search-index.js
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	root := fs.String("root", "..", "site root directory")
	norun := fs.Bool("norun", false, "check: skip running Go programs")
	fs.Parse(os.Args[2:])

	switch os.Args[1] {
	case "check":
		probs := Check(*root, CheckOptions{RunCode: !*norun})
		for _, p := range probs {
			fmt.Println(p)
		}
		if len(probs) > 0 {
			fmt.Printf("\n%d problem(s)\n", len(probs))
			os.Exit(1)
		}
		fmt.Println("site OK")
	case "embed":
		n, err := Embed(*root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("embedded %d code figures\n", n)
	case "index":
		n, err := WriteIndex(*root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %d search entries\n", n)
	case "qa":
		n, err := WriteQA(*root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("interview data: %d questions\n", n)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: sitekit check|embed|index|qa [-root DIR] [-norun]")
	os.Exit(2)
}
