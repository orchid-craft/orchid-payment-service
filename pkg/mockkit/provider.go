// Package mockkit contains shared simulation behavior for provider-specific mock adapters.
// It is intentionally not an implementation of any real gateway API.
package mockkit

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

type Provider struct {
	Name              string
	WebhookHeader     string
	WebhookToken      string
	ReferencePrefix   string
	CheckoutBaseURL   string
	VirtualAccountTag string
}

func (p Provider) normalizedName() string {
	return strings.ToLower(strings.TrimSpace(p.Name))
}

func (p Provider) defaults() Provider {
	if p.WebhookHeader == "" {
		p.WebhookHeader = "X-Mock-Token"
	}
	if p.WebhookToken == "" {
		p.WebhookToken = "local-mock-token"
	}
	if p.ReferencePrefix == "" {
		p.ReferencePrefix = p.normalizedName()
	}
	if p.CheckoutBaseURL == "" {
		p.CheckoutBaseURL = "https://mock-payment.local/" + p.normalizedName()
	}
	if p.VirtualAccountTag == "" {
		p.VirtualAccountTag = strings.ToUpper(p.normalizedName())
	}
	return p
}

func (p Provider) CreatePayment(
	_ context.Context,
	req port.CreatePaymentRequest,
) (*port.CreatePaymentResponse, error) {
	p = p.defaults()
	if p.normalizedName() == "" || req.PaymentID == "" || req.AttemptID == "" || req.Amount <= 0 {
		return nil, fmt.Errorf("invalid %s mock create payment request", p.Name)
	}

	expiry := req.ExpiresAt
	ref := p.ReferencePrefix + "-" + strings.ToUpper(req.AttemptID)
	response := &port.CreatePaymentResponse{
		ProviderReference: ref,
		Status:            domain.AttemptStatusPending,
		ExpiresAt:         &expiry,
	}

	switch req.Method {
	case domain.PaymentMethodQRIS:
		response.PaymentURL = p.CheckoutBaseURL + "/checkout/" + req.AttemptID
		response.QRCode = "MOCKQR|" + p.normalizedName() + "|" + ref + "|" + fmt.Sprint(req.Amount)
	case domain.PaymentMethodVA, domain.PaymentMethodBPD:
		sum := sha256.Sum256([]byte(p.normalizedName() + ":" + req.AttemptID))
		accountHash := int64(sum[0])<<32 |
			int64(sum[1])<<24 |
			int64(sum[2])<<16 |
			int64(sum[3])<<8 |
			int64(sum[4])
		response.AccountNumber = fmt.Sprintf(
			"%s%010d",
			p.VirtualAccountTag,
			accountHash,
		)
		response.PaymentURL = p.CheckoutBaseURL + "/va/" + req.AttemptID
	case domain.PaymentMethodCC, domain.PaymentMethodKKI:
		response.PaymentURL = p.CheckoutBaseURL + "/card/" + req.AttemptID
	case domain.PaymentMethodEWallet:
		response.PaymentURL = p.CheckoutBaseURL + "/ewallet/" + req.AttemptID
	default:
		return nil, fmt.Errorf("unsupported payment method %q", req.Method)
	}

	return response, nil
}

func (p Provider) GetPayment(
	_ context.Context,
	req port.GetPaymentRequest,
) (*port.GetPaymentResponse, error) {
	p = p.defaults()
	if req.ProviderReference == "" {
		return nil, fmt.Errorf("provider reference is required")
	}
	lowerReference := strings.ToLower(req.ProviderReference)
	lowerPrefix := strings.ToLower(p.ReferencePrefix)
	if !strings.HasPrefix(lowerReference, lowerPrefix+"-") {
		return nil, fmt.Errorf("provider reference does not belong to %s", p.normalizedName())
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
	p = p.defaults()
	var supplied string
	for k, v := range req.Headers {
		if strings.EqualFold(k, p.WebhookHeader) {
			supplied = v
			break
		}
	}
	if supplied == "" || supplied != p.WebhookToken {
		return nil, fmt.Errorf("invalid %s mock webhook token", p.normalizedName())
	}

	var event domain.PaymentEvent
	if err := json.Unmarshal(req.Body, &event); err != nil {
		return nil, fmt.Errorf("decode %s mock webhook: %w", p.normalizedName(), err)
	}
	if event.EventID == "" || event.ProviderReference == "" {
		return nil, fmt.Errorf("event_id and provider_reference are required")
	}
	if event.Provider == "" {
		event.Provider = p.normalizedName()
	}
	if !strings.EqualFold(event.Provider, p.normalizedName()) {
		return nil, fmt.Errorf("webhook provider mismatch")
	}

	lowerReference := strings.ToLower(event.ProviderReference)
	lowerPrefix := strings.ToLower(p.ReferencePrefix)
	if !strings.HasPrefix(lowerReference, lowerPrefix+"-") {
		return nil, fmt.Errorf("provider reference mismatch")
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
