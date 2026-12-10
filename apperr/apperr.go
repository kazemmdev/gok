// Package apperr holds the errors an action can return to say what went
// wrong. The HTTP layer renders them as JSON with the matching status code:
//
//	{"status": "Error", "message": "post not found"}
//
// Declare module errors once, in the module's errors.go:
//
//	var ErrPostNotFound = apperr.NotFound("post not found")
package apperr

import (
	"errors"
	"net/http"
)

// Error is an error with an HTTP status and an optional per-field map.
type Error struct {
	Status  int
	Message string
	Fields  map[string]string // validation errors: field -> message
	Err     error             // underlying cause, never shown to clients
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Err }

// Is makes errors.Is match two *Error values with the same status and message,
// so a module's ErrPostNotFound can be compared after wrapping.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Status == e.Status && t.Message == e.Message
}

// Wrap returns a copy of e that keeps cause for logs.
func (e *Error) Wrap(cause error) *Error {
	c := *e
	c.Err = cause
	return &c
}

// New makes an error with any status.
func New(status int, message string) *Error { return &Error{Status: status, Message: message} }

func BadRequest(message string) *Error   { return New(http.StatusBadRequest, message) }
func Unauthorized(message string) *Error { return New(http.StatusUnauthorized, message) }
func Forbidden(message string) *Error    { return New(http.StatusForbidden, message) }
func NotFound(message string) *Error     { return New(http.StatusNotFound, message) }
func Conflict(message string) *Error     { return New(http.StatusConflict, message) }

// Validation is a 422 with per-field messages.
func Validation(fields map[string]string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Message: "The given data was invalid.", Fields: fields}
}

// As returns err as an *Error if it is (or wraps) one.
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}
