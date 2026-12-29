package security

import "errors"

// ErrInvalidSigningMethod is returned when a JWT uses an unexpected signing method.
var ErrInvalidSigningMethod = errors.New("invalid signing method")
