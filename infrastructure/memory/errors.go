package memory

import "errors"

// In-memory store errors.
var (
	ErrPaymentAlreadyExists        = errors.New("payment for invoice already exists")
	ErrAttemptIdempotencyKeyExists = errors.New("attempt idempotency key already exists")
)
