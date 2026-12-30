// Package trace is exercise 07.
package trace

// Trace appends "enter <name>" to log right away and returns a function that
// appends "exit <name>". Use it as: defer Trace(&log, "name")()
func Trace(log *[]string, name string) func() {
	*log = append(*log, "enter "+name) // runs when the defer statement runs
	return func() {
		*log = append(*log, "exit "+name) // runs when the function returns
	}
}
