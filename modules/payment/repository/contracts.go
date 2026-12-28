package repository

import (
	"context"
	"errors"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

var ErrNotFound = errors.New("record not found")

type PaymentStore interface {
	CreatePayment(context.Context, *domain.Payment) error
	GetPaymentByID(context.Context, string) (*domain.Payment, error)
	GetPaymentByInvoiceID(context.Context, string) (*domain.Payment, error)
	CreateAttempt(context.Context, *domain.PaymentAttempt) error
	GetAttemptByID(context.Context, string) (*domain.PaymentAttempt, error)
	GetAttemptByProviderReference(context.Context, string, string) (*domain.PaymentAttempt, error)
	UpdateAttempt(context.Context, *domain.PaymentAttempt) error
	UpdatePayment(context.Context, *domain.Payment) error
	SaveWebhookEvent(context.Context, *domain.PaymentEvent) (bool, error)
}
