// Package xendit provides a Xendit adapter. When SecretKey is configured it
// calls the Xendit Payment Session API; otherwise it uses an internal mock
// gateway for local development.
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
	// providerName is the normalized provider name used in storage and routing.
	providerName = "xendit"
)

const (
	// defaultCallbackToken is used by the mock gateway when no token is set.
	defaultCallbackToken = "local-mock-token"
	// defaultBaseURL is the production Xendit API base URL.
	defaultBaseURL = "https://api.xendit.co"
	// defaultCountry is the default ISO country code for payment sessions.
	defaultCountry = "ID"
	// defaultMockEWallet is the e-wallet channel required by the mock gateway.
	defaultMockEWallet = channelOVO
)

const (
	// callbackTokenHeader is the local mock callback token header.
	callbackTokenHeader = "X-Xendit-Callback-Token"
	// realCallbackHeader is the official Xendit callback token header.
	realCallbackHeader = "x-callback-token"
)

type Provider struct {
	cfg     Config
	gateway gateway
	mock    bool
}

func New(cfg Config) *Provider {
	if cfg.CallbackToken == "" {
		cfg.CallbackToken = defaultCallbackToken
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.Country == "" {
		cfg.Country = defaultCountry
	}

	if cfg.SecretKey == "" {
		if cfg.EWalletChannel == "" {
			cfg.EWalletChannel = defaultMockEWallet
		}
		return &Provider{
			cfg:     cfg,
			gateway: newMockGateway(cfg),
			mock:    true,
		}
	}

	return &Provider{
		cfg:     cfg,
		gateway: newHTTPGateway(cfg),
	}
}

func (p *Provider) CreatePayment(
	ctx context.Context,
	req port.CreatePaymentRequest,
) (*port.CreatePaymentResponse, error) {
	payment, err := p.gateway.CreatePayment(
		ctx,
		paymentRequest{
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
		ProviderReference: payment.ID,
		Status:            mapStatus(payment.Status),
		PaymentURL:        payment.PaymentURL,
		QRCode:            payment.QRCode,
		AccountNumber:     payment.AccountNumber,
		ExpiresAt:         payment.ExpiresAt,
	}, nil
}

func (p *Provider) GetPayment(
	ctx context.Context,
	req port.GetPaymentRequest,
) (*port.GetPaymentResponse, error) {
	payment, err := p.gateway.GetPayment(ctx, req.ProviderReference)
	if err != nil {
		return nil, err
	}

	return &port.GetPaymentResponse{
		ProviderReference: payment.ID,
		Status:            mapStatus(payment.Status),
		Amount:            payment.Amount,
		Currency:          payment.Currency,
		PaidAt:            payment.PaidAt,
	}, nil
}

func (p *Provider) ParseWebhook(
	ctx context.Context,
	req port.WebhookRequest,
) (*domain.PaymentEvent, error) {
	suppliedToken := headerValue(req.Headers, realCallbackHeader)
	if suppliedToken == "" {
		suppliedToken = headerValue(req.Headers, callbackTokenHeader)
	}
	if suppliedToken == "" || suppliedToken != p.cfg.CallbackToken {
		return nil, fmt.Errorf("invalid xendit callback token")
	}

	if p.mock {
		return parseMockWebhook(req.Body)
	}
	return p.parseSessionWebhook(ctx, req.Body)
}

func parseMockWebhook(body []byte) (*domain.PaymentEvent, error) {
	var payload mockWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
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

func (p *Provider) parseSessionWebhook(
	ctx context.Context,
	body []byte,
) (*domain.PaymentEvent, error) {
	var payload sessionWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode xendit webhook: %w", err)
	}
	if payload.Data.PaymentSessionID == "" {
		return nil, fmt.Errorf("xendit webhook is missing payment_session_id")
	}

	status, err := mapWebhookStatus(payload.Event, payload.Data.Status)
	if err != nil {
		return nil, err
	}

	amount := payload.Data.Amount
	currency := payload.Data.Currency
	if amount <= 0 || currency == "" {
		details, fetchErr := p.gateway.GetPayment(
			ctx,
			payload.Data.PaymentSessionID,
		)
		if fetchErr != nil {
			return nil, fmt.Errorf(
				"fetch xendit session for webhook: %w",
				fetchErr,
			)
		}
		if amount <= 0 {
			amount = details.Amount
		}
		if currency == "" {
			currency = details.Currency
		}
	}

	eventID := strings.Join(
		[]string{
			payload.Event,
			payload.Data.PaymentSessionID,
			payload.Data.PaymentID,
			payload.Data.Status,
		},
		":",
	)
	var paidAt *time.Time
	if status == domain.AttemptStatusSucceeded {
		switch {
		case payload.Data.Updated != nil:
			paidAt = payload.Data.Updated
		case !payload.Created.IsZero():
			created := payload.Created
			paidAt = &created
		default:
			now := time.Now().UTC()
			paidAt = &now
		}
	}

	return &domain.PaymentEvent{
		EventID:           eventID,
		Provider:          providerName,
		ProviderReference: payload.Data.PaymentSessionID,
		Status:            status,
		Amount:            amount,
		Currency:          currency,
		PaidAt:            paidAt,
	}, nil
}

func mapWebhookStatus(
	event string,
	status string,
) (domain.AttemptStatus, error) {
	if strings.TrimSpace(status) != "" {
		mapped := mapStatus(status)
		switch mapped {
		case domain.AttemptStatusSucceeded,
			domain.AttemptStatusFailed,
			domain.AttemptStatusExpired,
			domain.AttemptStatusCancelled:
			return mapped, nil
		}
	}

	switch strings.ToLower(strings.TrimSpace(event)) {
	case "payment_session.completed":
		return domain.AttemptStatusSucceeded, nil
	case "payment_session.expired":
		return domain.AttemptStatusExpired, nil
	case "payment_session.canceled", "payment_session.cancelled":
		return domain.AttemptStatusCancelled, nil
	default:
		return "", fmt.Errorf("unsupported xendit webhook event %q", event)
	}
}

func mapStatus(status string) domain.AttemptStatus {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "ACTIVE", "PENDING", "REQUIRES_ACTION":
		return domain.AttemptStatusPending
	case "COMPLETED", "SUCCEEDED", "PAID":
		return domain.AttemptStatusSucceeded
	case "FAILED":
		return domain.AttemptStatusFailed
	case "EXPIRED":
		return domain.AttemptStatusExpired
	case "CANCELED", "CANCELLED":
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
