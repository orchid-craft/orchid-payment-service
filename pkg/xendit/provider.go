// Package xendit provides a Xendit-shaped adapter backed by an internal mock
// gateway. No Xendit HTTP API is called yet.
package xendit

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

const (
	providerName          = "xendit"
	defaultCallbackToken  = "local-mock-token"
	defaultBaseURL        = "https://api.xendit.co"
	defaultEWalletChannel = "OVO"
	callbackTokenHeader   = "X-Xendit-Callback-Token"
)

type Config struct {
	SecretKey      string
	CallbackToken  string
	BaseURL        string
	EWalletChannel string
}

type Provider struct {
	cfg     Config
	gateway gateway
}

func New(cfg Config) *Provider {
	if cfg.CallbackToken == "" {
		cfg.CallbackToken = defaultCallbackToken
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.EWalletChannel == "" {
		cfg.EWalletChannel = defaultEWalletChannel
	}
	return &Provider{
		cfg:     cfg,
		gateway: newMockGateway(cfg),
	}
}

func (p *Provider) CreatePayment(
	ctx context.Context,
	req port.CreatePaymentRequest,
) (*port.CreatePaymentResponse, error) {
	charge, err := p.gateway.CreateCharge(
		ctx,
		chargeRequest{
			PaymentID:      req.PaymentID,
			AttemptID:      req.AttemptID,
			InvoiceNumber:  req.InvoiceNumber,
			Amount:         req.Amount,
			Currency:       req.Currency,
			Method:         req.Method,
			Customer:       req.Customer,
			ExpiresAt:      req.ExpiresAt,
			CallbackURL:    req.CallbackURL,
			IdempotencyKey: req.IdempotencyKey,
			EWalletChannel: p.cfg.EWalletChannel,
		},
	)
	if err != nil {
		return nil, err
	}

	return &port.CreatePaymentResponse{
		ProviderReference: charge.ID,
		Status:            mapStatus(charge.Status),
		PaymentURL:        charge.CheckoutURL,
		QRCode:            charge.QRCode,
		AccountNumber:     charge.AccountNumber,
		ExpiresAt:         charge.ExpiresAt,
	}, nil
}

func (p *Provider) GetPayment(
	ctx context.Context,
	req port.GetPaymentRequest,
) (*port.GetPaymentResponse, error) {
	charge, err := p.gateway.GetCharge(ctx, req.ProviderReference)
	if err != nil {
		return nil, err
	}

	return &port.GetPaymentResponse{
		ProviderReference: charge.ID,
		Status:            mapStatus(charge.Status),
		Amount:            charge.Amount,
		Currency:          charge.Currency,
		PaidAt:            charge.PaidAt,
	}, nil
}

func (p *Provider) ParseWebhook(
	_ context.Context,
	req port.WebhookRequest,
) (*domain.PaymentEvent, error) {
	suppliedToken := headerValue(req.Headers, callbackTokenHeader)
	if suppliedToken == "" || suppliedToken != p.cfg.CallbackToken {
		return nil, fmt.Errorf("invalid xendit callback token")
	}

	var payload webhookPayload
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		return nil, fmt.Errorf("decode xendit webhook: %w", err)
	}
	if payload.EventID == "" || payload.ProviderReference == "" {
		return nil, fmt.Errorf("event_id and provider_reference are required")
	}
	if payload.Provider == "" {
		payload.Provider = providerName
	}
	if !strings.EqualFold(payload.Provider, providerName) {
		return nil, fmt.Errorf("webhook provider mismatch")
	}
	if !strings.HasPrefix(
		strings.ToLower(payload.ProviderReference),
		referencePrefix+"-",
	) {
		return nil, fmt.Errorf("provider reference mismatch")
	}

	status := mapStatus(payload.Status)
	switch status {
	case domain.AttemptStatusSucceeded,
		domain.AttemptStatusFailed,
		domain.AttemptStatusExpired,
		domain.AttemptStatusCancelled:
	default:
		return nil, fmt.Errorf("unsupported webhook status %q", payload.Status)
	}

	event := &domain.PaymentEvent{
		EventID:           payload.EventID,
		Provider:          providerName,
		ProviderReference: payload.ProviderReference,
		PaymentID:         payload.PaymentID,
		Status:            status,
		Amount:            payload.Amount,
		Currency:          payload.Currency,
		PaidAt:            payload.PaidAt,
	}
	if event.PaidAt == nil && event.Status == domain.AttemptStatusSucceeded {
		now := time.Now().UTC()
		event.PaidAt = &now
	}

	return event, nil
}

func mapStatus(status string) domain.AttemptStatus {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "PENDING":
		return domain.AttemptStatusPending
	case "SUCCEEDED", "PAID", "COMPLETED":
		return domain.AttemptStatusSucceeded
	case "FAILED":
		return domain.AttemptStatusFailed
	case "EXPIRED":
		return domain.AttemptStatusExpired
	case "CANCELLED":
		return domain.AttemptStatusCancelled
	default:
		return domain.AttemptStatusUnknown
	}
}

func headerValue(headers map[string]string, name string) string {
	for key, value := range headers {
		if strings.EqualFold(key, name) {
			return value
		}
	}
	return ""
}

var _ port.Provider = (*Provider)(nil)
