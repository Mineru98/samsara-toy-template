package domain

import (
	"errors"
	"fmt"
)

var (
	ErrValidation = errors.New("validation error")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
)

type Error struct {
	Kind    error
	Code    string
	Field   string
	Message string
}

func (e *Error) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s (%s): %s", e.Code, e.Field, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Kind
}

func ValidationError(code, field, message string) *Error {
	return &Error{
		Kind:    ErrValidation,
		Code:    code,
		Field:   field,
		Message: message,
	}
}

func NotFoundError(code, message string) *Error {
	return &Error{
		Kind:    ErrNotFound,
		Code:    code,
		Message: message,
	}
}

func ConflictError(code, field, message string) *Error {
	return &Error{
		Kind:    ErrConflict,
		Code:    code,
		Field:   field,
		Message: message,
	}
}
