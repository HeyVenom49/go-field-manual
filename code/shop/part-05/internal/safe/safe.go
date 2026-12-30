// Package safe stops a panic in one piece of work from crashing the
// whole shop.
package safe

import (
	"fmt"
	"runtime/debug"
)

// PanicError is a panic turned into an ordinary error. Stack shows where
// it happened, so it can be logged and fixed.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("panic: %v", e.Value)
}

// Do runs fn and returns its error. If fn panics, Do recovers and returns
// a *PanicError instead, so the caller keeps running.
func Do(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &PanicError{Value: r, Stack: debug.Stack()}
		}
	}()
	return fn()
}
