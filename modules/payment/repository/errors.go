package repository

import "errors"

// ErrNotFound is returned when a requested payment record does not exist.
var ErrNotFound = errors.New("record not found")
