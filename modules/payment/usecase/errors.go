package usecase

import (
	"errors"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/repository"
)

// Payment use case errors.
var (
	ErrNotFound                 = repository.ErrNotFound
	ErrIdempotencyConflict      = errors.New("idempotency key already used with different request")
	ErrInvoiceAmountRequired    = errors.New("invoice_id and positive amount are required")
	ErrCurrencyInvalid          = errors.New("currency must be a three-letter code")
	ErrIdempotencyKeyRequired   = errors.New("idempotency_key is required")
	ErrWebhookAmountMismatch    = errors.New("webhook amount mismatch")
	ErrWebhookCurrencyMismatch  = errors.New("webhook currency mismatch")
	ErrWebhookPaymentMismatch   = errors.New("webhook payment mismatch")
	ErrNoPaymentRouteConfigured = errors.New("at least one payment method route must be configured")
)
