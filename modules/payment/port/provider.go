package port

import (
	"context"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

type Customer struct {
	Name  string
	Email string
	Phone string
}

type CreatePaymentRequest struct {
	PaymentID      string
	AttemptID      string
	InvoiceNumber  string
	Amount         int64
	Currency       string
	Method         domain.PaymentMethod
	Customer       Customer
	ExpiresAt      time.Time
	CallbackURL    string
	IdempotencyKey string
}

type CreatePaymentResponse struct {
	ProviderReference string
	Status            domain.AttemptStatus
	PaymentURL        string
	QRCode            string
	AccountNumber     string
	ExpiresAt         *time.Time
}

type GetPaymentRequest struct {
	ProviderReference string
}

type GetPaymentResponse struct {
	ProviderReference string
	Status            domain.AttemptStatus
	Amount            int64
	Currency          string
	PaidAt            *time.Time
}

type WebhookRequest struct {
	Headers map[string]string
	Body    []byte
}

// Provider is the normalized contract consumed by the payment application.
// Implementations must verify webhook authenticity before returning an event.
type Provider interface {
	CreatePayment(context.Context, CreatePaymentRequest) (*CreatePaymentResponse, error)
	GetPayment(context.Context, GetPaymentRequest) (*GetPaymentResponse, error)
	ParseWebhook(context.Context, WebhookRequest) (*domain.PaymentEvent, error)
}
