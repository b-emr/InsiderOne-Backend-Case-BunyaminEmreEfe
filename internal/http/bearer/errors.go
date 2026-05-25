package bearer

import "errors"

var (
	// ErrMissing is returned when the Authorization header is absent.
	ErrMissing = errors.New("authorization header required")
	// ErrInvalidScheme is returned when the header is not Bearer.
	ErrInvalidScheme = errors.New("authorization header must use Bearer scheme")
	// ErrEmptyToken is returned when the Bearer token is blank.
	ErrEmptyToken = errors.New("bearer token is required")
)
