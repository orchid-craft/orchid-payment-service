package xendit

import (
	"context"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

type gateway interface {
	CreateCharge(context.Context, chargeRequest) (*chargeResponse, error)
	GetCharge(context.Context, string) (*chargeResponse, error)
}

type chargeRequest struct {
	PaymentID      string
	AttemptID      string
	InvoiceNumber  string
	Amount         int64
	Currency       string
	Method         domain.PaymentMethod
	Customer       port.Customer
	ExpiresAt      time.Time
	CallbackURL    string
	IdempotencyKey string
	EWalletChannel string
}

type chargeResponse struct {
	ID            string
	Status        string
	CheckoutURL   string
	QRCode        string
	AccountNumber string
	ExpiresAt     *time.Time
	Amount        int64
	Currency      string
	PaidAt        *time.Time
}

type webhookPayload struct {
	EventID           string     `json:"event_id"`
	Provider          string     `json:"provider"`
	ProviderReference string     `json:"provider_reference"`
	PaymentID         string     `json:"payment_id"`
	Status            string     `json:"status"`
	Amount            int64      `json:"amount"`
	Currency          string     `json:"currency"`
	PaidAt            *time.Time `json:"paid_at,omitempty"`
}
