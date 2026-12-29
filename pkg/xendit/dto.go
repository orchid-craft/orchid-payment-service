package xendit

import (
	"context"
	"net/http"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

type gateway interface {
	CreatePayment(
		context.Context,
		paymentRequest,
	) (*paymentResponse, error)
	GetPayment(
		context.Context,
		string,
	) (*paymentResponse, error)
}

type paymentRequest struct {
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

type paymentResponse struct {
	ID            string
	Status        string
	PaymentURL    string
	QRCode        string
	AccountNumber string
	ExpiresAt     *time.Time
	Amount        int64
	Currency      string
	PaidAt        *time.Time
}

type mockWebhookPayload struct {
	EventID           string     `json:"event_id"`
	Provider          string     `json:"provider"`
	ProviderReference string     `json:"provider_reference"`
	PaymentID         string     `json:"payment_id"`
	Status            string     `json:"status"`
	Amount            int64      `json:"amount"`
	Currency          string     `json:"currency"`
	PaidAt            *time.Time `json:"paid_at,omitempty"`
}

type createSessionRequest struct {
	ReferenceID            string            `json:"reference_id"`
	SessionType            string            `json:"session_type"`
	Mode                   string            `json:"mode"`
	Amount                 int64             `json:"amount"`
	Currency               string            `json:"currency"`
	Country                string            `json:"country"`
	Customer               *sessionCustomer  `json:"customer,omitempty"`
	AllowedPaymentChannels []string          `json:"allowed_payment_channels,omitempty"`
	ExpiresAt              *time.Time        `json:"expires_at,omitempty"`
	Description            string            `json:"description,omitempty"`
	SuccessReturnURL       string            `json:"success_return_url,omitempty"`
	CancelReturnURL        string            `json:"cancel_return_url,omitempty"`
	Metadata               map[string]string `json:"metadata,omitempty"`
}

type sessionCustomer struct {
	Type             string                  `json:"type"`
	ReferenceID      string                  `json:"reference_id"`
	Email            string                  `json:"email,omitempty"`
	MobileNumber     string                  `json:"mobile_number,omitempty"`
	IndividualDetail sessionIndividualDetail `json:"individual_detail"`
}

type sessionIndividualDetail struct {
	GivenNames string `json:"given_names"`
	Surname    string `json:"surname,omitempty"`
}

type sessionResponse struct {
	PaymentSessionID string     `json:"payment_session_id"`
	ReferenceID      string     `json:"reference_id"`
	Status           string     `json:"status"`
	PaymentLinkURL   string     `json:"payment_link_url"`
	Amount           int64      `json:"amount"`
	Currency         string     `json:"currency"`
	ExpiresAt        *time.Time `json:"expires_at"`
	Created          time.Time  `json:"created"`
	Updated          time.Time  `json:"updated"`
	PaymentID        string     `json:"payment_id"`
	PaymentRequestID string     `json:"payment_request_id"`
}

type sessionWebhookPayload struct {
	Event   string             `json:"event"`
	Created time.Time          `json:"created"`
	Data    sessionWebhookData `json:"data"`
}

type sessionWebhookData struct {
	PaymentSessionID string     `json:"payment_session_id"`
	ReferenceID      string     `json:"reference_id"`
	PaymentID        string     `json:"payment_id"`
	PaymentRequestID string     `json:"payment_request_id"`
	Status           string     `json:"status"`
	Amount           int64      `json:"amount"`
	Currency         string     `json:"currency"`
	Updated          *time.Time `json:"updated"`
}

type apiErrorResponse struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
}

// Config holds the Xendit adapter configuration. When SecretKey is empty,
// the adapter uses the internal mock gateway.
type Config struct {
	SecretKey       string
	CallbackToken   string
	BaseURL         string
	Country         string
	EWalletChannel  string
	AllowedChannels map[domain.PaymentMethod][]string
	HTTPClient      *http.Client
}
