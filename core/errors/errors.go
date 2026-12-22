// Package errors defines domain-safe typed errors that driving adapters
// (HTTP, CGI, CLI) can map cleanly to status codes or exit codes without
// coupling the Domain layer to any transport protocol.
package errors

import (
	"errors"
	"fmt"
)

// Kind classifies an error into a transport-agnostic category.
type Kind string

const (
	KindInternal     Kind = "internal"
	KindValidation   Kind = "validation"
	KindNotFound     Kind = "not_found"
	KindUnauthorized Kind = "unauthorized"
	KindForbidden    Kind = "forbidden"
	KindConflict     Kind = "conflict"
)

// FieldError describes a single field-level validation issue.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error is Project Anvil's structured, transport-agnostic error type.
type Error struct {
	Kind    Kind         `json:"kind"`
	Code    string       `json:"code,omitempty"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
	Cause   error        `json:"-"`
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Kind, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Cause
}

// New creates a new typed Error.
func New(kind Kind, message string) *Error {
	return &Error{Kind: kind, Message: message}
}

// Wrap wraps an underlying error with a typed Error.
func Wrap(kind Kind, message string, cause error) *Error {
	return &Error{Kind: kind, Message: message, Cause: cause}
}

// NotFound returns a KindNotFound error.
func NotFound(message string) *Error {
	return New(KindNotFound, message)
}

// Validation returns a KindValidation error with optional field details.
func Validation(message string, fields ...FieldError) *Error {
	return &Error{Kind: KindValidation, Message: message, Fields: fields}
}

// Unauthorized returns a KindUnauthorized error.
func Unauthorized(message string) *Error {
	return New(KindUnauthorized, message)
}

// Forbidden returns a KindForbidden error.
func Forbidden(message string) *Error {
	return New(KindForbidden, message)
}

// Conflict returns a KindConflict error.
func Conflict(message string) *Error {
	return New(KindConflict, message)
}

// Internal returns a KindInternal error wrapping an optional cause.
func Internal(message string, cause error) *Error {
	return Wrap(KindInternal, message, cause)
}

// AsError extracts a *Error from err if present.
func AsError(err error) (*Error, bool) {
	if err == nil {
		return nil, false
	}
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

// KindOf returns the Kind of err, defaulting to KindInternal for unknown errors.
func KindOf(err error) Kind {
	if e, ok := AsError(err); ok {
		return e.Kind
	}
	return KindInternal
}
