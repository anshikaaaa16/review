package services

import "errors"

var (
	ErrNotFound  = errors.New("resource not found")
	ErrForbidden = errors.New("action forbidden")
)

// ValidationError carries a domain rule failure tied to a field name.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string { return e.Message }

func Invalid(field, msg string) error {
	return ValidationError{Field: field, Message: msg}
}
