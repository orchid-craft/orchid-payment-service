package handler

import "errors"

// ErrNoHandlerRegistered is returned when no handler matches an event type.
var ErrNoHandlerRegistered = errors.New("no handler registered event type")
