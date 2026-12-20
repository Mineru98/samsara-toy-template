package application

import (
	"errors"
	"fmt"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
)

type ErrorKind string

const (
	KindValidation ErrorKind = "validation"
	KindNotFound   ErrorKind = "not_found"
	KindConflict   ErrorKind = "conflict"
	KindInternal   ErrorKind = "internal"
)

type FieldError struct {
	Field   string
	Message string
}

type AppError struct {
	Kind    ErrorKind
	Code    string
	Message string
	Fields  []FieldError
	Cause   error
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func MapError(err error) error {
	if err == nil {
		return nil
	}
	var existing *AppError
	if errors.As(err, &existing) {
		return existing
	}

	var domErr *domain.Error
	if errors.As(err, &domErr) {
		var fields []FieldError
		if domErr.Field != "" {
			fields = []FieldError{{Field: domErr.Field, Message: domErr.Message}}
		}
		switch {
		case errors.Is(domErr, domain.ErrValidation):
			return &AppError{
				Kind:    KindValidation,
				Code:    domErr.Code,
				Message: domErr.Message,
				Fields:  fields,
				Cause:   err,
			}
		case errors.Is(domErr, domain.ErrNotFound):
			return &AppError{
				Kind:    KindNotFound,
				Code:    domErr.Code,
				Message: domErr.Message,
				Cause:   err,
			}
		case errors.Is(domErr, domain.ErrConflict):
			return &AppError{
				Kind:    KindConflict,
				Code:    domErr.Code,
				Message: domErr.Message,
				Fields:  fields,
				Cause:   err,
			}
		}
	}

	return &AppError{
		Kind:    KindInternal,
		Code:    "INTERNAL_ERROR",
		Message: "an unexpected internal error occurred",
		Cause:   err,
	}
}
