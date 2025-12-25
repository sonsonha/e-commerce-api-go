package errors

import "fmt"

// Custom error types to differentiate different types of errors
// Helps handler return appropriate HTTP status code

// ErrNotFound is error when resource is not found
type ErrNotFound struct {
	Resource string
	ID       string
}

func (e *ErrNotFound) Error() string {
	return fmt.Sprintf("%s with id %s not found", e.Resource, e.ID)
}

// ErrUnauthorized is error when user is not logged in
type ErrUnauthorized struct {
	Message string
}

func (e *ErrUnauthorized) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "unauthorized"
}

// ErrForbidden is error when user is not authorized
type ErrForbidden struct {
	Message string
}

func (e *ErrForbidden) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "forbidden"
}

// ErrBadRequest is error when request is invalid
type ErrBadRequest struct {
	Message string
}

func (e *ErrBadRequest) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "bad request"
}

// ErrConflict is error when there is a conflict (e.g. email already exists)
type ErrConflict struct {
	Message string
}

func (e *ErrConflict) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "conflict"
}

// ErrInternal is error when there is an internal server error
type ErrInternal struct {
	Message string
	Err     error
}

func (e *ErrInternal) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "internal server error"
}

func (e *ErrInternal) Unwrap() error {
	return e.Err
}
