package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/repository"
)

type CreatePaymentCommand struct {
	InvoiceID      string               `json:"invoice_id"`
	InvoiceNumber  string               `json:"invoice_number"`
	Amount         int64                `json:"amount"`
	Currency       string               `json:"currency"`
	Method         domain.PaymentMethod `json:"method"`
	Customer       port.Customer        `json:"customer"`
	IdempotencyKey string               `json:"idempotency_key"`
	CallbackURL    string               `json:"callback_url"`
	ExpiresAt      time.Time            `json:"expires_at"`
}

type CreatePaymentResult struct {
	Payment *domain.Payment        `json:"payment"`
	Attempt *domain.PaymentAttempt `json:"attempt"`
}

type PaymentUsecase struct {
	store           repository.PaymentStore
	router          *ProviderRouter
	defaultCurrency string
}

func NewPaymentUsecase(
	store repository.PaymentStore,
	router *ProviderRouter,
	defaultCurrency string,
) *PaymentUsecase {
	return &PaymentUsecase{
		store:           store,
		router:          router,
		defaultCurrency: strings.ToUpper(defaultCurrency),
	}
}

func (u *PaymentUsecase) Create(
	ctx context.Context,
	cmd CreatePaymentCommand,
) (*CreatePaymentResult, error) {
	if err := u.validateCreateCommand(&cmd); err != nil {
		return nil, err
	}

	existing, found, err := u.findExistingResult(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if found {
		return existing, nil
	}

	providerName, provider, err := u.router.Resolve(cmd.Method)
	if err != nil {
		return nil, err
	}

	payment, attempt, err := newPaymentAggregate(cmd, providerName)
	if err != nil {
		return nil, err
	}
	if err := u.persistNewPayment(ctx, payment, attempt); err != nil {
		return nil, err
	}

	response, callErr := provider.CreatePayment(
		ctx,
		newProviderRequest(cmd, payment, attempt),
	)
	if callErr != nil {
		return u.markAttemptUnknown(ctx, payment, attempt, callErr)
	}
	if response == nil {
		return u.markAttemptUnknown(
			ctx,
			payment,
			attempt,
			ErrProviderResponseEmpty,
		)
	}

	applyProviderResponse(attempt, response)
	if err := u.store.UpdateAttempt(ctx, attempt); err != nil {
		return nil, err
	}
	return &CreatePaymentResult{
		Payment: payment,
		Attempt: attempt,
	}, nil
}

func (u *PaymentUsecase) validateCreateCommand(
	cmd *CreatePaymentCommand,
) error {
	if cmd.InvoiceID == "" || cmd.Amount <= 0 {
		return ErrInvoiceAmountRequired
	}
	if err := cmd.Method.Validate(); err != nil {
		return err
	}
	if cmd.Currency == "" {
		cmd.Currency = u.defaultCurrency
	}
	cmd.Currency = strings.ToUpper(strings.TrimSpace(cmd.Currency))
	if len(cmd.Currency) != 3 {
		return ErrCurrencyInvalid
	}
	if cmd.IdempotencyKey == "" {
		return ErrIdempotencyKeyRequired
	}
	return nil
}

func (u *PaymentUsecase) findExistingResult(
	ctx context.Context,
	cmd CreatePaymentCommand,
) (*CreatePaymentResult, bool, error) {
	existing, err := u.store.GetPaymentByInvoiceID(ctx, cmd.InvoiceID)
	if errors.Is(err, ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if existing.Amount != cmd.Amount ||
		existing.Currency != cmd.Currency ||
		existing.Method != cmd.Method {
		return nil, false, ErrIdempotencyConflict
	}

	result, err := u.resultWithLatestAttempt(ctx, existing)
	if err != nil {
		return nil, false, err
	}
	return result, true, nil
}

func newPaymentAggregate(
	cmd CreatePaymentCommand,
	providerName ProviderName,
) (*domain.Payment, *domain.PaymentAttempt, error) {
	paymentID, err := newID()
	if err != nil {
		return nil, nil, newIdentifierGenerationError(err)
	}
	attemptID, err := newID()
	if err != nil {
		return nil, nil, newIdentifierGenerationError(err)
	}

	now := time.Now().UTC()
	payment := &domain.Payment{
		ID:        paymentID,
		InvoiceID: cmd.InvoiceID,
		Amount:    cmd.Amount,
		Currency:  cmd.Currency,
		Method:    cmd.Method,
		Status:    domain.PaymentStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := payment.Validate(); err != nil {
		return nil, nil, err
	}

	attempt := &domain.PaymentAttempt{
		ID:             attemptID,
		PaymentID:      paymentID,
		AttemptNumber:  firstAttemptNumber,
		Provider:       string(providerName),
		IdempotencyKey: cmd.IdempotencyKey,
		Method:         cmd.Method,
		Status:         domain.AttemptStatusInitiated,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	return payment, attempt, nil
}

func newProviderRequest(
	cmd CreatePaymentCommand,
	payment *domain.Payment,
	attempt *domain.PaymentAttempt,
) port.CreatePaymentRequest {
	expiresAt := cmd.ExpiresAt
	if expiresAt.IsZero() {
		expiresAt = payment.CreatedAt.Add(defaultPaymentExpiry)
	}
	return port.CreatePaymentRequest{
		PaymentID:      payment.ID,
		AttemptID:      attempt.ID,
		InvoiceNumber:  cmd.InvoiceNumber,
		Amount:         cmd.Amount,
		Currency:       cmd.Currency,
		Method:         cmd.Method,
		Customer:       cmd.Customer,
		ExpiresAt:      expiresAt,
		CallbackURL:    cmd.CallbackURL,
		IdempotencyKey: cmd.IdempotencyKey,
	}
}

func (u *PaymentUsecase) persistNewPayment(
	ctx context.Context,
	payment *domain.Payment,
	attempt *domain.PaymentAttempt,
) error {
	if err := u.store.CreatePayment(ctx, payment); err != nil {
		return err
	}
	return u.store.CreateAttempt(ctx, attempt)
}

func (u *PaymentUsecase) markAttemptUnknown(
	ctx context.Context,
	payment *domain.Payment,
	attempt *domain.PaymentAttempt,
	callErr error,
) (*CreatePaymentResult, error) {
	attempt.Status = domain.AttemptStatusUnknown
	attempt.UpdatedAt = time.Now().UTC()
	_ = u.store.UpdateAttempt(ctx, attempt)
	return &CreatePaymentResult{
		Payment: payment,
		Attempt: attempt,
	}, newProviderOutcomeUncertainError(callErr)
}

func applyProviderResponse(
	attempt *domain.PaymentAttempt,
	response *port.CreatePaymentResponse,
) {
	attempt.ProviderReference = response.ProviderReference
	attempt.Status = response.Status
	attempt.PaymentURL = response.PaymentURL
	attempt.QRCode = response.QRCode
	attempt.AccountNumber = response.AccountNumber
	attempt.ExpiresAt = response.ExpiresAt
	attempt.UpdatedAt = time.Now().UTC()
}

func (u *PaymentUsecase) resultWithLatestAttempt(
	ctx context.Context,
	payment *domain.Payment,
) (*CreatePaymentResult, error) {
	attempts, err := u.store.ListAttempts(ctx, payment.ID)
	if err != nil {
		return nil, err
	}

	result := &CreatePaymentResult{Payment: payment}
	if len(attempts) > 0 {
		result.Attempt = attempts[len(attempts)-1]
	}
	return result, nil
}

func (u *PaymentUsecase) Get(
	ctx context.Context,
	id string,
) (*CreatePaymentResult, error) {
	payment, err := u.store.GetPaymentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return u.resultWithLatestAttempt(ctx, payment)
}

func (u *PaymentUsecase) HandleWebhook(
	ctx context.Context,
	providerName ProviderName,
	req port.WebhookRequest,
) error {
	provider, err := u.router.ResolveProvider(providerName)
	if err != nil {
		return err
	}

	event, err := provider.ParseWebhook(ctx, req)
	if err != nil {
		return err
	}

	attempt, err := u.store.GetAttemptByProviderReference(
		ctx,
		event.Provider,
		event.ProviderReference,
	)
	if err != nil {
		return err
	}
	payment, err := u.store.GetPaymentByID(ctx, attempt.PaymentID)
	if err != nil {
		return err
	}
	if err := validateWebhookEvent(event, attempt, payment); err != nil {
		return err
	}

	inserted, err := u.store.SaveWebhookEvent(ctx, event)
	if err != nil {
		return err
	}
	if !inserted || attempt.Status == domain.AttemptStatusSucceeded {
		return nil
	}
	return u.applyWebhookEvent(ctx, attempt, payment, event)
}

func validateWebhookEvent(
	event *domain.PaymentEvent,
	attempt *domain.PaymentAttempt,
	payment *domain.Payment,
) error {
	if event.Amount != payment.Amount {
		return ErrWebhookAmountMismatch
	}
	if event.Currency != "" &&
		!strings.EqualFold(event.Currency, payment.Currency) {
		return ErrWebhookCurrencyMismatch
	}
	if event.PaymentID != "" && event.PaymentID != attempt.PaymentID {
		return ErrWebhookPaymentMismatch
	}
	return nil
}

func (u *PaymentUsecase) applyWebhookEvent(
	ctx context.Context,
	attempt *domain.PaymentAttempt,
	payment *domain.Payment,
	event *domain.PaymentEvent,
) error {
	now := time.Now().UTC()
	attempt.Status = event.Status
	attempt.PaidAt = event.PaidAt
	attempt.UpdatedAt = now
	if err := u.store.UpdateAttempt(ctx, attempt); err != nil {
		return err
	}

	applyPaymentStatus(payment, event, now)
	return u.store.UpdatePayment(ctx, payment)
}

func applyPaymentStatus(
	payment *domain.Payment,
	event *domain.PaymentEvent,
	now time.Time,
) {
	if status, ok := domain.PaymentStatusForAttempt(event.Status); ok {
		payment.Status = status
	}
	if event.Status == domain.AttemptStatusSucceeded {
		payment.PaidAt = event.PaidAt
	}
	payment.UpdatedAt = now
}

func newID() (string, error) {
	random := make([]byte, generatedIDByteLength)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return hex.EncodeToString(random), nil
}
