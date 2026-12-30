// Package trace is exercise 07.
package trace

// Trace appends "enter <name>" to log right away and returns a function that
// appends "exit <name>". Use it as: defer Trace(&log, "name")()
func Trace(log *[]string, name string) func() {
	panic("TODO: append now, and return a closure that appends later")
}
