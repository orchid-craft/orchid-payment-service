// Package mockkit contains shared simulation behavior for provider-specific
// mock adapters. It is intentionally not an implementation of any real gateway
// API.
package mockkit

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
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

func (p Provider) withDefaults() Provider {
	if p.WebhookHeader == "" {
		p.WebhookHeader = defaultWebhookHeader
	}
	if p.WebhookToken == "" {
		p.WebhookToken = defaultWebhookToken
	}
	if p.ReferencePrefix == "" {
		p.ReferencePrefix = p.normalizedName()
	}
	if p.CheckoutBaseURL == "" {
		p.CheckoutBaseURL = defaultCheckoutBaseURLPrefix + p.normalizedName()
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
	p = p.withDefaults()
	name := p.normalizedName()
	if name == "" || req.PaymentID == "" ||
		req.AttemptID == "" || req.Amount <= 0 {
		return nil, newInvalidCreatePaymentRequestError(name)
	}

	response := p.newCreateResponse(req)
	if err := p.applyPaymentInstructions(response, req); err != nil {
		return nil, err
	}
	return response, nil
}

func (p Provider) newCreateResponse(
	req port.CreatePaymentRequest,
) *port.CreatePaymentResponse {
	expiry := req.ExpiresAt
	return &port.CreatePaymentResponse{
		ProviderReference: p.reference(req.AttemptID),
		Status:            domain.AttemptStatusPending,
		ExpiresAt:         &expiry,
	}
}

func (p Provider) applyPaymentInstructions(
	response *port.CreatePaymentResponse,
	req port.CreatePaymentRequest,
) error {
	switch req.Method {
	case domain.PaymentMethodQRIS:
		response.PaymentURL = p.CheckoutBaseURL + checkoutPath + req.AttemptID
		response.QRCode = fmt.Sprintf(
			qrCodeFormat,
			p.normalizedName(),
			response.ProviderReference,
			req.Amount,
		)
	case domain.PaymentMethodVA, domain.PaymentMethodBPD:
		response.AccountNumber = p.virtualAccountNumber(req.AttemptID)
		response.PaymentURL =
			p.CheckoutBaseURL + virtualAccountPath + req.AttemptID
	case domain.PaymentMethodCC, domain.PaymentMethodKKI:
		response.PaymentURL = p.CheckoutBaseURL + cardPath + req.AttemptID
	case domain.PaymentMethodEWallet:
		response.PaymentURL = p.CheckoutBaseURL + ewalletPath + req.AttemptID
	default:
		return newUnsupportedPaymentMethodError(req.Method)
	}
	return nil
}

func (p Provider) reference(attemptID string) string {
	return p.ReferencePrefix + referenceSeparator + strings.ToUpper(attemptID)
}

func (p Provider) hasReferencePrefix(reference string) bool {
	prefix := p.ReferencePrefix + referenceSeparator
	return strings.HasPrefix(strings.ToLower(reference), strings.ToLower(prefix))
}

func (p Provider) virtualAccountNumber(attemptID string) string {
	sum := sha256.Sum256(
		[]byte(p.normalizedName() + accountHashInputSep + attemptID),
	)
	accountHash := binary.BigEndian.Uint32(sum[:accountHashBytes])
	return fmt.Sprintf(accountNumberFormat, p.VirtualAccountTag, accountHash)
}

func (p Provider) GetPayment(
	_ context.Context,
	req port.GetPaymentRequest,
) (*port.GetPaymentResponse, error) {
	p = p.withDefaults()
	if req.ProviderReference == "" {
		return nil, errProviderReferenceRequired
	}
	if !p.hasReferencePrefix(req.ProviderReference) {
		return nil, newProviderReferenceMismatchError(p.normalizedName())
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
	p = p.withDefaults()
	suppliedToken := headerValue(req.Headers, p.WebhookHeader)
	if suppliedToken == "" ||
		subtle.ConstantTimeCompare(
			[]byte(suppliedToken),
			[]byte(p.WebhookToken),
		) != 1 {
		return nil, newInvalidWebhookTokenError(p.normalizedName())
	}

	var event domain.PaymentEvent
	if err := json.Unmarshal(req.Body, &event); err != nil {
		return nil, newDecodeWebhookError(p.normalizedName(), err)
	}
	if err := p.validateWebhookEvent(&event); err != nil {
		return nil, err
	}
	if event.PaidAt == nil && event.Status == domain.AttemptStatusSucceeded {
		now := time.Now().UTC()
		event.PaidAt = &now
	}
	return &event, nil
}

func (p Provider) validateWebhookEvent(event *domain.PaymentEvent) error {
	if event.EventID == "" || event.ProviderReference == "" {
		return errWebhookRequiredFields
	}
	if event.Provider == "" {
		event.Provider = p.normalizedName()
	}
	if !strings.EqualFold(event.Provider, p.normalizedName()) {
		return errWebhookProviderMismatch
	}
	if !p.hasReferencePrefix(event.ProviderReference) {
		return errProviderReferenceMismatch
	}
	if !event.Status.IsTerminal() {
		return newUnsupportedWebhookStatusError(string(event.Status))
	}
	return nil
}

func headerValue(headers map[string]string, name string) string {
	for key, value := range headers {
		if strings.EqualFold(key, name) {
			return value
		}
	}
	return ""
}

var _ port.Provider = Provider{}
