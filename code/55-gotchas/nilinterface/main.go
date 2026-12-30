// The nil interface trap: an interface holds (type, value). It is nil only
// when BOTH are nil. A nil *MyErr stored in an error has a type, so the
// error is not nil.
package main

import (
	"errors"
	"fmt"
)

type MyErr struct{ Code int }

func (e *MyErr) Error() string { return fmt.Sprintf("code %d", e.Code) }

// validate is buggy: it returns a typed nil pointer as an error.
func validate(ok bool) error {
	var e *MyErr // nil pointer
	if !ok {
		e = &MyErr{Code: 400}
	}
	return e // (type=*MyErr, value=nil) when ok: NOT a nil error
}

// validateFixed returns a literal nil when there's no error.
func validateFixed(ok bool) error {
	if !ok {
		return &MyErr{Code: 400}
	}
	return nil
}

func main() {
	err := validate(true)
	fmt.Printf("buggy:  err == nil? %v  (dynamic type %T, holds a nil *MyErr: %v)\n", err == nil, err, err == (*MyErr)(nil))

	err = validateFixed(true)
	fmt.Printf("fixed:  err == nil? %v  (dynamic type %T)\n", err == nil, err)

	// The same trap with any:
	var p *int
	var x any = p
	fmt.Println("any holding a nil *int == nil?", x == nil)

	// errors.As still finds the concrete type through wrapping:
	err = fmt.Errorf("handler: %w", validateFixed(false))
	var me *MyErr
	fmt.Println("errors.As finds *MyErr:", errors.As(err, &me), me.Code)
}
