// The typed-nil trap with errors: a nil *ValidationError returned as an error
// is NOT nil, so the success path looks like a failure.
package main

import "fmt"

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

func validateBuggy(email string) error {
	var verr *ValidationError
	if email == "" {
		verr = &ValidationError{"email"}
	}
	return verr // BUG: non-nil interface holding a nil pointer
}

func validate(email string) error {
	if email == "" {
		return &ValidationError{"email"}
	}
	return nil
}

func save(email string, check func(string) error) string {
	if err := check(email); err != nil {
		return fmt.Sprintf("rejected (err type %T)", err)
	}
	return "saved"
}

func main() {
	fmt.Println("buggy:", save("asha@x.io", validateBuggy))
	fmt.Println("fixed:", save("asha@x.io", validate))
	fmt.Println("fixed, empty:", save("", validate))
}
