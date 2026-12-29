package mock

import (
	"errors"
	"fmt"
)

// Mock provider errors.
var (
	errInvalidCreatePaymentRequest = errors.New(
		"invalid create payment request",
	)
	errProviderReferenceRequired = errors.New(
		"provider reference is required",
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
)

func newDecodeWebhookError(err error) error {
	return fmt.Errorf("%w: %w", errWebhookDecode, err)
}

func newUnsupportedWebhookStatusError(status string) error {
	return fmt.Errorf("%w %q", errUnsupportedWebhookStatus, status)
}
