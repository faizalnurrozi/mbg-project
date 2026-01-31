package common

import (
	"errors"
	"fmt"
)

// Common error types
var (
	// ErrNotFound is returned when a resource is not found
	ErrNotFound = errors.New("resource not found")
	
	// ErrInvalidInput is returned when input validation fails
	ErrInvalidInput = errors.New("invalid input")
	
	// ErrUnauthorized is returned when authentication fails
	ErrUnauthorized = errors.New("unauthorized")
	
	// ErrForbidden is returned when user lacks permission
	ErrForbidden = errors.New("forbidden")
	
	// ErrConflict is returned when there's a conflict (e.g., duplicate entry)
	ErrConflict = errors.New("conflict")
	
	// ErrInternal is returned for internal server errors
	ErrInternal = errors.New("internal server error")
	
	// ErrBadRequest is returned for bad requests
	ErrBadRequest = errors.New("bad request")
)

// AppError represents an application error with additional context
type AppError struct {
	Code    string
	Message string
	Err     error
	Details map[string]interface{}
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap implements the unwrap interface for error chains
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new application error
func NewAppError(code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
		Details: make(map[string]interface{}),
	}
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(key string, value interface{}) *AppError {
	e.Details[key] = value
	return e
}

// NotFoundError creates a not found error
func NotFoundError(resource string, identifier string) *AppError {
	return NewAppError(
		"NOT_FOUND",
		fmt.Sprintf("%s not found", resource),
		ErrNotFound,
	).WithDetails("resource", resource).WithDetails("identifier", identifier)
}

// ValidationError creates a validation error
func ValidationError(message string, field string) *AppError {
	return NewAppError(
		"VALIDATION_ERROR",
		message,
		ErrInvalidInput,
	).WithDetails("field", field)
}

// ConflictError creates a conflict error
func ConflictError(message string) *AppError {
	return NewAppError(
		"CONFLICT",
		message,
		ErrConflict,
	)
}

// UnauthorizedError creates an unauthorized error
func UnauthorizedError(message string) *AppError {
	return NewAppError(
		"UNAUTHORIZED",
		message,
		ErrUnauthorized,
	)
}

// ForbiddenError creates a forbidden error
func ForbiddenError(message string) *AppError {
	return NewAppError(
		"FORBIDDEN",
		message,
		ErrForbidden,
	)
}

// InternalError creates an internal error
func InternalError(message string, err error) *AppError {
	return NewAppError(
		"INTERNAL_ERROR",
		message,
		err,
	)
}
