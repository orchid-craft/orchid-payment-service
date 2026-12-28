package mock

import (
	"context"
	"encoding/json"
	"fmt"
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

func (p Provider) name() string {
	if p.Name == "" {
		return "mock"
	}
	return strings.ToLower(p.Name)
}

func (p Provider) CreatePayment(
	_ context.Context,
	req port.CreatePaymentRequest,
) (*port.CreatePaymentResponse, error) {
	if req.PaymentID == "" || req.AttemptID == "" || req.Amount <= 0 {
		return nil, fmt.Errorf("invalid create payment request")
	}

	expiry := req.ExpiresAt
	return &port.CreatePaymentResponse{
		ProviderReference: p.name() + "-" + req.AttemptID,
		Status:            domain.AttemptStatusPending,
		PaymentURL:        "https://mock-payment.local/pay/" + req.AttemptID,
		QRCode:            "MOCKQR:" + req.AttemptID,
		AccountNumber:     "MOCK-" + req.AttemptID,
		ExpiresAt:         &expiry,
	}, nil
}

func (p Provider) GetPayment(
	_ context.Context,
	req port.GetPaymentRequest,
) (*port.GetPaymentResponse, error) {
	if req.ProviderReference == "" {
		return nil, fmt.Errorf("provider reference is required")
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
	token := p.WebhookToken
	if token == "" {
		token = "local-mock-token"
	}
	if req.Headers["X-Mock-Token"] != token {
		return nil, fmt.Errorf("invalid mock webhook token")
	}

	var event domain.PaymentEvent
	if err := json.Unmarshal(req.Body, &event); err != nil {
		return nil, fmt.Errorf("decode mock webhook: %w", err)
	}
	if event.EventID == "" || event.ProviderReference == "" {
		return nil, fmt.Errorf("event_id and provider_reference are required")
	}
	if event.Provider == "" {
		event.Provider = p.name()
	}
	if event.Provider != p.name() {
		return nil, fmt.Errorf("webhook provider mismatch")
	}

	switch event.Status {
	case domain.AttemptStatusSucceeded,
		domain.AttemptStatusFailed,
		domain.AttemptStatusExpired,
		domain.AttemptStatusCancelled:
	default:
		return nil, fmt.Errorf("unsupported webhook status %q", event.Status)
	}

	if event.PaidAt == nil && event.Status == domain.AttemptStatusSucceeded {
		now := time.Now().UTC()
		event.PaidAt = &now
	}

	return &event, nil
}

var _ port.Provider = Provider{}
