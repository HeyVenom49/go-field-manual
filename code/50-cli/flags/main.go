// The standard flag package: flag sets, typed flags, a custom flag.Value,
// and what parsing does with good and bad input. Each "linkctl-like"
// command line below is parsed by a fresh FlagSet.
package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
)

// tags is a custom flag type: it must implement String and Set.
// Set is called once per occurrence, so -tag a -tag b collects both.
type tags []string

func (t *tags) String() string { return strings.Join(*t, ",") }
func (t *tags) Set(v string) error {
	if v == "" {
		return fmt.Errorf("tag must not be empty")
	}
	*t = append(*t, v)
	return nil
}

func parse(line string) {
	fs := flag.NewFlagSet("report", flag.ContinueOnError) // return errors, don't exit
	var errOut strings.Builder
	fs.SetOutput(&errOut)
	limit := fs.Int("limit", 100, "maximum rows")
	since := fs.Duration("since", 24*time.Hour, "only links newer than this")
	dry := fs.Bool("dry-run", false, "print what would happen")
	var tg tags
	fs.Var(&tg, "tag", "filter by tag (repeatable)")

	fmt.Printf("$ %s\n", line)
	err := fs.Parse(strings.Fields(line)[1:])
	if err != nil {
		fmt.Printf("  error: %v\n", err)
		return
	}
	fmt.Printf("  limit=%d since=%v dry-run=%v tags=%v args=%q\n", *limit, *since, *dry, tg, fs.Args())
}

func main() {
	parse("report")                                       // all defaults
	parse("report -limit 5 -since 2h30m out.csv")         // typed values, then positional args
	parse("report --limit=5 -dry-run -tag go -tag web x") // -x and --x are the same; bools need no value
	parse("report out.csv -limit 5")                      // parsing stops at the first non-flag
	parse("report -- -limit")                             // -- ends flags: "-limit" is an argument
	parse("report -limit five")                           // bad value
	parse("report -since 3days")                          // bad duration
	parse("report -tag=")                                 // custom Set rejects it
	parse("report -verbose")                              // unknown flag

	// -h asks for help: Parse returns flag.ErrHelp after printing defaults.
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Int("limit", 100, "maximum rows")
	fmt.Println("$ report -h\n  error is flag.ErrHelp:", fs.Parse([]string{"-h"}) == flag.ErrHelp)
}
