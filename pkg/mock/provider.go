package mock

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"strings"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

// Provider simulates a gateway. Webhook authentication is deliberately a
// local-only test token, not production security.
type Provider struct {
	Name         string
	WebhookToken string
}

func (p Provider) providerName() string {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return defaultProviderName
	}
	return strings.ToLower(name)
}

func (p Provider) webhookToken() string {
	if p.WebhookToken == "" {
		return defaultWebhookToken
	}
	return p.WebhookToken
}

func (p Provider) CreatePayment(
	_ context.Context,
	req port.CreatePaymentRequest,
) (*port.CreatePaymentResponse, error) {
	if req.PaymentID == "" || req.AttemptID == "" || req.Amount <= 0 {
		return nil, errInvalidCreatePaymentRequest
	}

	expiry := req.ExpiresAt
	return &port.CreatePaymentResponse{
		ProviderReference: p.providerName() + referenceSeparator + req.AttemptID,
		Status:            domain.AttemptStatusPending,
		PaymentURL:        paymentURLBase + req.AttemptID,
		QRCode:            qrCodePrefix + req.AttemptID,
		AccountNumber:     accountNumberPrefix + req.AttemptID,
		ExpiresAt:         &expiry,
	}, nil
}

func (p Provider) GetPayment(
	_ context.Context,
	req port.GetPaymentRequest,
) (*port.GetPaymentResponse, error) {
	if req.ProviderReference == "" {
		return nil, errProviderReferenceRequired
	}

	return &port.GetPaymentResponse{
		ProviderReference: req.ProviderReference,
		Status:            domain.AttemptStatusPending,
	}, nil
}

func (p Provider) ParseWebhook(
	_ context.Context,
	req port.WebhookRequest,
) (*domain.PaymentEvent, error) {
	name := p.providerName()
	token := p.webhookToken()
	suppliedToken := req.Headers[webhookTokenHeader]
	if suppliedToken == "" ||
		subtle.ConstantTimeCompare(
			[]byte(suppliedToken),
			[]byte(token),
		) != 1 {
		return nil, errInvalidWebhookToken
	}

	var event domain.PaymentEvent
	if err := json.Unmarshal(req.Body, &event); err != nil {
		return nil, newDecodeWebhookError(err)
	}
	if err := p.validateWebhookEvent(&event, name); err != nil {
		return nil, err
	}
	if event.PaidAt == nil && event.Status == domain.AttemptStatusSucceeded {
		now := time.Now().UTC()
		event.PaidAt = &now
	}
	return &event, nil
}

func (p Provider) validateWebhookEvent(
	event *domain.PaymentEvent,
	name string,
) error {
	if event.EventID == "" || event.ProviderReference == "" {
		return errWebhookRequiredFields
	}
	if event.Provider == "" {
		event.Provider = name
	}
	if !strings.EqualFold(event.Provider, name) {
		return errWebhookProviderMismatch
	}
	if !event.Status.IsTerminal() {
		return newUnsupportedWebhookStatusError(string(event.Status))
	}
	return nil
}

var _ port.Provider = Provider{}
