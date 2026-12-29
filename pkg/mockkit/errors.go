package mockkit

import (
	"errors"
	"fmt"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

// Mock adapter errors.
var (
	errInvalidCreatePaymentRequest = errors.New(
		"invalid mock create payment request",
	)
	errProviderReferenceRequired = errors.New(
		"provider reference is required",
	)
	errProviderReferenceMismatch = errors.New(
		"provider reference mismatch",
	)
	errInvalidWebhookToken = errors.New(
		"invalid mock webhook token",
	)
	errWebhookDecode         = errors.New("decode mock webhook")
	errWebhookRequiredFields = errors.New(
		"event_id and provider_reference are required",
	)
	errWebhookProviderMismatch = errors.New(
		"webhook provider mismatch",
	)
	errUnsupportedWebhookStatus = errors.New(
		"unsupported webhook status",
	)
	errUnsupportedPaymentMethod = errors.New(
		"unsupported payment method",
	)
)

func newUnsupportedPaymentMethodError(
	method domain.PaymentMethod,
) error {
	return fmt.Errorf("%w %q", errUnsupportedPaymentMethod, method)
}

func newInvalidCreatePaymentRequestError(name string) error {
	return fmt.Errorf("%w for %s", errInvalidCreatePaymentRequest, name)
}

func newProviderReferenceMismatchError(name string) error {
	return fmt.Errorf("%w for %s", errProviderReferenceMismatch, name)
}

func newInvalidWebhookTokenError(name string) error {
	return fmt.Errorf("%w for %s", errInvalidWebhookToken, name)
}

func newDecodeWebhookError(name string, err error) error {
	return fmt.Errorf("%w for %s: %w", errWebhookDecode, name, err)
}

func newUnsupportedWebhookStatusError(status string) error {
	return fmt.Errorf("%w %q", errUnsupportedWebhookStatus, status)
}
