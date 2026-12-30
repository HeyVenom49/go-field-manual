// An interface is nil only if BOTH its type and value are nil.
// Returning a typed nil pointer as an error creates a non-nil error.
package main

import "fmt"

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

// buggy returns a *ValidationError that is nil, but wrapped in a non-nil interface.
func buggy(email string) error {
	var verr *ValidationError // nil pointer
	if email == "" {
		verr = &ValidationError{Field: "email"}
	}
	return verr // the interface now holds (type=*ValidationError, value=nil)
}

// fixed returns a literal nil when there is no error.
func fixed(email string) error {
	if email == "" {
		return &ValidationError{Field: "email"}
	}
	return nil
}

func main() {
	err := buggy("asha@x.io")
	fmt.Println("buggy: err != nil ?", err != nil)
	fmt.Printf("buggy: dynamic type %T, pointer inside is nil: %v\n", err, err == (*ValidationError)(nil))

	err = fixed("asha@x.io")
	fmt.Println("fixed: err != nil ?", err != nil)
}
