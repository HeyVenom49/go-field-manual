// Package validation is exercise 34.
package validation

import "strings"

// ValidationError says which field is invalid and why.
type ValidationError struct {
	Field, Msg string
}

// Error formats the error as "<Field>: <Msg>".
func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

// ValidateUser checks that name isn't blank and age is between 0 and 150,
// returning a *ValidationError for the first problem, or nil.
func ValidateUser(name string, age int) error {
	if strings.TrimSpace(name) == "" {
		return &ValidationError{Field: "name", Msg: "must not be empty"}
	}
	if age < 0 || age > 150 {
		return &ValidationError{Field: "age", Msg: "must be between 0 and 150"}
	}
	return nil // a literal nil, never a nil *ValidationError
}
