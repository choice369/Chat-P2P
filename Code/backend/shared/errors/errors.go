// Package errors defines the application error codes and the AppError type
// shared across backend modules.
package errors

import (
	stderrors "errors"
	"fmt"
)

// Code is a stable, machine-readable error category.
type Code string

const (
	CodeNotFound         Code = "NOT_FOUND"
	CodeInvalidInput     Code = "INVALID_INPUT"
	CodeUnauthorized     Code = "UNAUTHORIZED"
	CodeConflict         Code = "CONFLICT"
	CodePeerOffline      Code = "PEER_OFFLINE"
	CodeTimeout          Code = "TIMEOUT"
	CodeIO               Code = "IO"
	CodeChecksumMismatch Code = "CHECKSUM_MISMATCH"
	CodeCanceled         Code = "CANCELED"
	CodeInternal         Code = "INTERNAL"
)

// AppError is an error carrying a stable code, a human-readable message and an
// optional underlying cause.
type AppError struct {
	Code    Code
	Message string
	Err     error
}

// Error implements the error interface.
func (e *AppError) Error() string {
	switch {
	case e.Message != "" && e.Err != nil:
		return e.Message + ": " + e.Err.Error()
	case e.Message != "":
		return e.Message
	case e.Err != nil:
		return e.Err.Error()
	default:
		return string(e.Code)
	}
}

// Unwrap returns the underlying error so errors.Is/errors.As can traverse it.
func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates an AppError with the given code and message.
func New(code Code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Newf creates an AppError with a formatted message.
func Newf(code Code, format string, args ...any) *AppError {
	return &AppError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// Wrap wraps an existing error with a code and a message.
func Wrap(code Code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// Wrapf wraps an existing error with a code and a formatted message.
func Wrapf(code Code, format string, err error, args ...any) *AppError {
	return &AppError{Code: code, Message: fmt.Sprintf(format, args...), Err: err}
}

// CodeOf returns the AppError code found in err's chain. It returns an empty
// code for nil errors and CodeInternal for errors that are not AppErrors.
func CodeOf(err error) Code {
	if err == nil {
		return ""
	}
	var appErr *AppError
	if stderrors.As(err, &appErr) {
		return appErr.Code
	}
	return CodeInternal
}

// Is reports whether err is or wraps an AppError with the given code.
func Is(err error, code Code) bool {
	var appErr *AppError
	return stderrors.As(err, &appErr) && appErr.Code == code
}
