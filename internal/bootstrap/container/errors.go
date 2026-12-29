package container

import (
	"errors"
	"fmt"
)

// Payment container errors.
var (
	ErrInvalidPaymentConfig = errors.New("invalid payment configuration")
	ErrInitPaymentRouter    = errors.New(
		"initialize payment provider router",
	)
)

func newInvalidPaymentConfigError(err error) error {
	return fmt.Errorf("%w: %w", ErrInvalidPaymentConfig, err)
}

func newInitPaymentRouterError(err error) error {
	return fmt.Errorf("%w: %w", ErrInitPaymentRouter, err)
}
