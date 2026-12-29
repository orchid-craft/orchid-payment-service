package config

import (
	"errors"
	"fmt"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/usecase"
)

// Payment configuration errors.
var (
	ErrPaymentDefaultCurrencyRequired = errors.New(
		"payment default currency is required",
	)
	ErrPaymentRoutingRequired = errors.New(
		"payment routing must configure at least one method",
	)
	ErrPaymentRouteUnknownProvider = errors.New(
		"payment method references unknown provider",
	)
	ErrPaymentRouteDisabledProvider = errors.New(
		"payment method references disabled provider",
	)
)

func newPaymentRouteUnknownProviderError(
	method domain.PaymentMethod,
	provider usecase.ProviderName,
) error {
	return fmt.Errorf(
		"%w: method=%s provider=%s",
		ErrPaymentRouteUnknownProvider,
		method,
		provider,
	)
}

func newPaymentRouteDisabledProviderError(
	method domain.PaymentMethod,
	provider usecase.ProviderName,
) error {
	return fmt.Errorf(
		"%w: method=%s provider=%s",
		ErrPaymentRouteDisabledProvider,
		method,
		provider,
	)
}
