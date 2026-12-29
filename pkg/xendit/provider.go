// Package xendit provides a Xendit adapter. When SecretKey is configured it
// calls the Xendit Payment Session API; otherwise it uses an internal mock
// gateway for local development.
package xendit

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"strings"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

type Provider struct {
	cfg     Config
	gateway gateway
	mock    bool
}

func New(cfg Config) *Provider {
	cfg = withDefaults(cfg)
	if cfg.SecretKey == "" {
		if cfg.EWalletChannel == "" {
			cfg.EWalletChannel = defaultMockEWallet
		}
		return &Provider{
			cfg:     cfg,
			gateway: newMockGateway(),
			mock:    true,
		}
	}

	return &Provider{
		cfg:     cfg,
		gateway: newHTTPGateway(cfg),
	}
}

func withDefaults(cfg Config) Config {
	if cfg.CallbackToken == "" {
		cfg.CallbackToken = defaultCallbackToken
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.Country == "" {
		cfg.Country = defaultCountry
	}
	return cfg
}

func (p *Provider) CreatePayment(
	ctx context.Context,
	req port.CreatePaymentRequest,
) (*port.CreatePaymentResponse, error) {
	payment, err := p.gateway.CreatePayment(
		ctx,
		newGatewayPaymentRequest(req, p.cfg.EWalletChannel),
	)
	if err != nil {
		return nil, err
	}
	return newPortCreatePaymentResponse(payment), nil
}

func newGatewayPaymentRequest(
	req port.CreatePaymentRequest,
	eWalletChannel string,
) paymentRequest {
	return paymentRequest{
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
		EWalletChannel: eWalletChannel,
	}
}

func newPortCreatePaymentResponse(
	payment *paymentResponse,
) *port.CreatePaymentResponse {
	return &port.CreatePaymentResponse{
		ProviderReference: payment.ID,
		Status:            normalizeAttemptStatus(payment.Status),
		PaymentURL:        payment.PaymentURL,
		QRCode:            payment.QRCode,
		AccountNumber:     payment.AccountNumber,
		ExpiresAt:         payment.ExpiresAt,
	}
}

func (p *Provider) GetPayment(
	ctx context.Context,
	req port.GetPaymentRequest,
) (*port.GetPaymentResponse, error) {
	payment, err := p.gateway.GetPayment(ctx, req.ProviderReference)
	if err != nil {
		return nil, err
	}
	return newPortGetPaymentResponse(payment), nil
}

func newPortGetPaymentResponse(
	payment *paymentResponse,
) *port.GetPaymentResponse {
	return &port.GetPaymentResponse{
		ProviderReference: payment.ID,
		Status:            normalizeAttemptStatus(payment.Status),
		Amount:            payment.Amount,
		Currency:          payment.Currency,
		PaidAt:            payment.PaidAt,
	}
}

func (p *Provider) ParseWebhook(
	ctx context.Context,
	req port.WebhookRequest,
) (*domain.PaymentEvent, error) {
	if err := p.authorizeWebhook(req.Headers); err != nil {
		return nil, err
	}
	if p.mock {
		return parseMockWebhook(req.Body)
	}
	return p.parseSessionWebhook(ctx, req.Body)
}

func (p *Provider) authorizeWebhook(headers map[string]string) error {
	suppliedToken := headerValue(headers, headerCallbackToken)
	if suppliedToken == "" {
		suppliedToken = headerValue(headers, headerMockCallbackToken)
	}
	if suppliedToken == "" ||
		subtle.ConstantTimeCompare(
			[]byte(suppliedToken),
			[]byte(p.cfg.CallbackToken),
		) != 1 {
		return errInvalidCallbackToken
	}
	return nil
}

func parseMockWebhook(body []byte) (*domain.PaymentEvent, error) {
	var payload mockWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, newDecodeWebhookError(err)
	}
	if payload.EventID == "" || payload.ProviderReference == "" {
		return nil, errWebhookRequiredFields
	}
	if payload.Provider == "" {
		payload.Provider = providerName
	}
	if !strings.EqualFold(payload.Provider, providerName) {
		return nil, errWebhookProviderMismatch
	}
	if !hasMockReferencePrefix(payload.ProviderReference) {
		return nil, errWebhookReferenceMismatch
	}

	status := normalizeAttemptStatus(payload.Status)
	if !status.IsTerminal() {
		return nil, newUnsupportedWebhookStatusError(payload.Status)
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
	ensureSucceededPaidAt(event)
	return event, nil
}

func ensureSucceededPaidAt(event *domain.PaymentEvent) {
	if event.PaidAt != nil ||
		event.Status != domain.AttemptStatusSucceeded {
		return
	}
	now := time.Now().UTC()
	event.PaidAt = &now
}

func (p *Provider) parseSessionWebhook(
	ctx context.Context,
	body []byte,
) (*domain.PaymentEvent, error) {
	var payload sessionWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, newDecodeWebhookError(err)
	}
	if payload.Data.PaymentSessionID == "" {
		return nil, errWebhookMissingSessionID
	}

	status, err := mapWebhookStatus(payload.Event, payload.Data.Status)
	if err != nil {
		return nil, err
	}

	amount, currency, err := p.resolveWebhookDetails(ctx, payload.Data)
	if err != nil {
		return nil, err
	}

	event := &domain.PaymentEvent{
		EventID:           sessionWebhookEventID(payload),
		Provider:          providerName,
		ProviderReference: payload.Data.PaymentSessionID,
		Status:            status,
		Amount:            amount,
		Currency:          currency,
	}
	if status == domain.AttemptStatusSucceeded {
		event.PaidAt = sessionWebhookPaidAt(payload, time.Now().UTC())
	}
	return event, nil
}

func (p *Provider) resolveWebhookDetails(
	ctx context.Context,
	data sessionWebhookData,
) (int64, string, error) {
	amount := data.Amount
	currency := data.Currency
	if amount > 0 && currency != "" {
		return amount, currency, nil
	}

	details, err := p.gateway.GetPayment(ctx, data.PaymentSessionID)
	if err != nil {
		return 0, "", newFetchSessionForWebhookError(err)
	}
	if amount <= 0 {
		amount = details.Amount
	}
	if currency == "" {
		currency = details.Currency
	}
	return amount, currency, nil
}

func sessionWebhookEventID(payload sessionWebhookPayload) string {
	return strings.Join(
		[]string{
			payload.Event,
			payload.Data.PaymentSessionID,
			payload.Data.PaymentID,
			payload.Data.Status,
		},
		webhookEventIDSeparator,
	)
}

func sessionWebhookPaidAt(
	payload sessionWebhookPayload,
	now time.Time,
) *time.Time {
	switch {
	case payload.Data.Updated != nil:
		return payload.Data.Updated
	case !payload.Created.IsZero():
		created := payload.Created
		return &created
	default:
		return &now
	}
}

func mapWebhookStatus(
	event string,
	status string,
) (domain.AttemptStatus, error) {
	if strings.TrimSpace(status) != "" {
		mapped := normalizeAttemptStatus(status)
		if mapped.IsTerminal() {
			return mapped, nil
		}
	}

	switch strings.ToLower(strings.TrimSpace(event)) {
	case eventPaymentSessionCompleted:
		return domain.AttemptStatusSucceeded, nil
	case eventPaymentSessionExpired:
		return domain.AttemptStatusExpired, nil
	case eventPaymentSessionCanceled, eventPaymentSessionCancelled:
		return domain.AttemptStatusCancelled, nil
	default:
		return "", newUnsupportedWebhookEventError(event)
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
