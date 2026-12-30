// Package validation is exercise 34.
package validation

// ValidationError says which field is invalid and why.
type ValidationError struct {
	Field, Msg string
}

// Error formats the error as "<Field>: <Msg>".
func (e *ValidationError) Error() string { panic("TODO") }

// ValidateUser checks that name isn't blank and age is between 0 and 150,
// returning a *ValidationError for the first problem, or nil.
func ValidateUser(name string, age int) error {
	panic("TODO: return a plain nil on success, not a nil *ValidationError")
}
