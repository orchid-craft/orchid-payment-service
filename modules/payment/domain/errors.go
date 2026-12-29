package domain

import (
	"errors"
	"fmt"
)

// Payment lifecycle and validation errors.
var (
	ErrPaymentAlreadySucceeded  = errors.New("payment has already succeeded")
	ErrPaymentIDRequired        = errors.New("payment ID and invoice ID are required")
	ErrPaymentAmountInvalid     = errors.New("payment amount must be greater than zero")
	ErrPaymentCurrencyInvalid   = errors.New("currency must be a three-letter code")
	ErrUnsupportedPaymentMethod = errors.New("unsupported payment method")
)

func newUnsupportedPaymentMethodError(method PaymentMethod) error {
	return fmt.Errorf("%w: %q", ErrUnsupportedPaymentMethod, method)
}
