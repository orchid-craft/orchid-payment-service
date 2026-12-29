package usecase

import (
	"errors"
	"fmt"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/repository"
)

// Payment use case errors.
var (
	ErrNotFound            = repository.ErrNotFound
	ErrIdempotencyConflict = errors.New(
		"idempotency key already used with different request",
	)
	ErrInvoiceAmountRequired = errors.New(
		"invoice_id and positive amount are required",
	)
	ErrCurrencyInvalid = errors.New(
		"currency must be a three-letter code",
	)
	ErrIdempotencyKeyRequired = errors.New(
		"idempotency_key is required",
	)
	ErrWebhookAmountMismatch = errors.New(
		"webhook amount mismatch",
	)
	ErrWebhookCurrencyMismatch = errors.New(
		"webhook currency mismatch",
	)
	ErrWebhookPaymentMismatch = errors.New(
		"webhook payment mismatch",
	)
	ErrNoPaymentRouteConfigured = errors.New(
		"at least one payment method route must be configured",
	)
	ErrProviderRegistrationInvalid = errors.New(
		"provider name and implementation are required",
	)
	ErrProviderRouteNotConfigured = errors.New(
		"no provider configured for payment method",
	)
	ErrProviderNotRegistered = errors.New(
		"provider is not registered",
	)
	ErrIdentifierGenerationFailed = errors.New(
		"generate payment identifiers",
	)
	ErrProviderOutcomeUncertain = errors.New(
		"provider outcome is uncertain; reconcile before retry",
	)
	ErrProviderResponseEmpty = errors.New(
		"provider returned an empty payment response",
	)
)

func newProviderUnregisteredForMethodError(
	method domain.PaymentMethod,
	name ProviderName,
) error {
	return fmt.Errorf(
		"%w: payment method %s references %q",
		ErrProviderNotRegistered,
		method,
		name,
	)
}

func newProviderRouteNotConfiguredError(
	method domain.PaymentMethod,
) error {
	return fmt.Errorf(
		"%w: %s",
		ErrProviderRouteNotConfigured,
		method,
	)
}

func newProviderNotRegisteredError(name ProviderName) error {
	return fmt.Errorf("%w: %q", ErrProviderNotRegistered, name)
}

func newIdentifierGenerationError(err error) error {
	return fmt.Errorf("%w: %w", ErrIdentifierGenerationFailed, err)
}

func newProviderOutcomeUncertainError(err error) error {
	return fmt.Errorf("%w: %w", ErrProviderOutcomeUncertain, err)
}
