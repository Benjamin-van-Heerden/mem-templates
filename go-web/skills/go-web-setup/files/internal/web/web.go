// Package web holds what every feature's handlers share: the handler type, the errors handlers return, htmx request
// and response helpers, and table queries. It renders nothing itself; internal/server turns errors into pages.
package web

import (
	"errors"
	"fmt"
	"net/http"
)

// HandlerFunc is the shape of every handler: it writes a response, or returns an error that the server turns into
// the right status and error page (or error fragment, for htmx requests). Never call http.Error.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Error is an error with an HTTP status and a message that is safe to show the user.
type Error struct {
	Status  int
	Message string
	Err     error // the cause, logged but never shown
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%d %s: %v", e.Status, e.Message, e.Err)
	}
	return fmt.Sprintf("%d %s", e.Status, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

// NotFound means the thing asked for does not exist, or the user may not know that it does.
func NotFound(msg string) error { return &Error{Status: http.StatusNotFound, Message: msg} }

// Forbidden means the user is signed in but lacks the permission.
func Forbidden(msg string) error { return &Error{Status: http.StatusForbidden, Message: msg} }

// BadRequest means the request itself is malformed (not a form the user can correct: render that with status 422).
func BadRequest(msg string) error { return &Error{Status: http.StatusBadRequest, Message: msg} }

// TooManyRequests means the caller must wait before trying again.
func TooManyRequests(msg string) error {
	return &Error{Status: http.StatusTooManyRequests, Message: msg}
}

// StatusOf returns the status an error maps to: its own for an *Error, 500 for anything else.
func StatusOf(err error) (int, string) {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Status, e.Message
	}
	return http.StatusInternalServerError, "Something went wrong. Please try again."
}
