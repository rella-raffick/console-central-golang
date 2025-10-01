package errors

import (
	"errors"
	"fmt"
)

type AppError struct {
	Message string
	Code    int
	Status  string
	Err     error
}

const (
	InternalServerErrorCode = 500
	NotFoundErrorCode       = 404
	BadRequestErrorCode     = 400
	UnauthorizedErrorCode   = 401
	ForbiddenErrorCode      = 403
	NewConflictErrorCode    = 409

	InternalServerErrorStatus = "Internal Server Error"
	NotFoundErrorStatus       = "Not Found"
	BadRequestErrorStatus     = "Bad Request"
	UnauthorizedErrorStatus   = "Unauthorized"
	ForbiddenErrorStatus      = "Forbidden"
	NewConflictErrorStatus    = "Conflict"
)

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap allows errors.Unwrap to retrieve the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewNotFoundError creates a 404 Not Found error
func NewNotFoundError(message string, err error) *AppError {
	return &AppError{
		Message: fmt.Sprintf("Not Found: %s", message),
		Code:    NotFoundErrorCode,
		Status:  NotFoundErrorStatus,
		Err:     err,
	}
}

// NewBadRequestError creates a 400 Bad Request error
func NewBadRequestError(message string, err error) *AppError {
	return &AppError{
		Message: fmt.Sprintf("Bad Request: %s", message),
		Code:    BadRequestErrorCode,
		Status:  BadRequestErrorStatus,
		Err:     err,
	}
}

// NewInternalServerError creates a 500 Internal Server Error
func NewInternalServerError(message string, err error) *AppError {
	return &AppError{
		Message: fmt.Sprintf("Internal Server Error: %s", message),
		Code:    InternalServerErrorCode,
		Status:  InternalServerErrorStatus,
		Err:     err,
	}
}

// NewUnauthorizedError creates a 401 Unauthorized error
func NewUnauthorizedError(message string, err error) *AppError {
	return &AppError{
		Message: fmt.Sprintf("Unauthorized: %s", message),
		Code:    UnauthorizedErrorCode,
		Status:  UnauthorizedErrorStatus,
		Err:     err,
	}
}

// NewForbiddenError creates a 403 Forbidden error
func NewForbiddenError(message string, err error) *AppError {
	return &AppError{
		Message: fmt.Sprintf("Forbidden: %s", message),
		Code:    ForbiddenErrorCode,
		Status:  ForbiddenErrorStatus,
		Err:     err,
	}
}

// NewConflictError creates a 409 Conflict error
func NewConflictError(message string, err error) *AppError {
	return &AppError{
		Message: fmt.Sprintf("Conflict: %s", message),
		Code:    NewConflictErrorCode,
		Status:  NewConflictErrorStatus,
		Err:     err,
	}
}

func WrapError(message string, err error) *AppError {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		// If it's already an AppError, just wrap the message
		return &AppError{
			Message: fmt.Sprintf("%s: %s", message, appErr.Message),
			Code:    appErr.Code,
			Status:  appErr.Status,
			Err:     appErr.Err,
		}
	}
	// Otherwise, create a new InternalServerError
	return NewInternalServerError(message, err)
}
