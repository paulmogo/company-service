package domain

import "errors"

var (
	// ErrNotFound is returned when a company is not found
	ErrNotFound = errors.New("company not found")

	// ErrAlreadyExists is returned when a company with the same name already exists
	ErrAlreadyExists = errors.New("company with this name already exists")

	// ErrInvalidInput is returned when input validation fails
	ErrInvalidInput = errors.New("invalid input")

	// ErrUnauthorized is returned when authentication fails
	ErrUnauthorized = errors.New("unauthorized")

	// ErrInvalidToken is returned when JWT token is invalid
	ErrInvalidToken = errors.New("invalid token")
)
