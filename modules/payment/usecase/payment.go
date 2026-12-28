package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/repository"
)

var (
	ErrNotFound            = repository.ErrNotFound
	ErrIdempotencyConflict = errors.New("idempotency key already used with different request")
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
	if cmd.InvoiceID == "" || cmd.Amount <= 0 {
		return nil, fmt.Errorf("invoice_id and positive amount are required")
	}
	if err := cmd.Method.Validate(); err != nil {
		return nil, err
	}
	if cmd.Currency == "" {
		cmd.Currency = u.defaultCurrency
	}
	cmd.Currency = strings.ToUpper(cmd.Currency)
	if len(cmd.Currency) != 3 {
		return nil, fmt.Errorf("currency must be a three-letter code")
	}
	if cmd.IdempotencyKey == "" {
		return nil, fmt.Errorf("idempotency_key is required")
	}

	if existing, err := u.store.GetPaymentByInvoiceID(ctx, cmd.InvoiceID); err == nil {
		if existing.Amount != cmd.Amount ||
			existing.Currency != cmd.Currency ||
			existing.Method != cmd.Method {
			return nil, ErrIdempotencyConflict
		}
		return u.latestResult(ctx, existing)
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	providerName, provider, err := u.router.Resolve(cmd.Method)
	if err != nil {
		return nil, err
	}

	paymentID, attemptID := newID(), newID()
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
		return nil, err
	}

	attempt := &domain.PaymentAttempt{
		ID:             attemptID,
		PaymentID:      paymentID,
		AttemptNumber:  1,
		Provider:       string(providerName),
		IdempotencyKey: cmd.IdempotencyKey,
		Method:         cmd.Method,
		Status:         domain.AttemptStatusInitiated,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := u.store.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}
	if err := u.store.CreateAttempt(ctx, attempt); err != nil {
		return nil, err
	}

	expires := cmd.ExpiresAt
	if expires.IsZero() {
		expires = now.Add(30 * time.Minute)
	}
	response, callErr := provider.CreatePayment(
		ctx,
		port.CreatePaymentRequest{
			PaymentID:      payment.ID,
			AttemptID:      attempt.ID,
			InvoiceNumber:  cmd.InvoiceNumber,
			Amount:         cmd.Amount,
			Currency:       cmd.Currency,
			Method:         cmd.Method,
			Customer:       cmd.Customer,
			ExpiresAt:      expires,
			CallbackURL:    cmd.CallbackURL,
			IdempotencyKey: cmd.IdempotencyKey,
		},
	)
	if callErr != nil {
		attempt.Status = domain.AttemptStatusUnknown
		attempt.UpdatedAt = time.Now().UTC()
		_ = u.store.UpdateAttempt(ctx, attempt)
		return &CreatePaymentResult{
			Payment: payment,
			Attempt: attempt,
		}, fmt.Errorf("provider outcome is uncertain; reconcile before retry: %w", callErr)
	}

	attempt.ProviderReference = response.ProviderReference
	attempt.Status = response.Status
	attempt.PaymentURL = response.PaymentURL
	attempt.QRCode = response.QRCode
	attempt.AccountNumber = response.AccountNumber
	attempt.ExpiresAt = response.ExpiresAt
	attempt.UpdatedAt = time.Now().UTC()
	if err := u.store.UpdateAttempt(ctx, attempt); err != nil {
		return nil, err
	}

	return &CreatePaymentResult{
		Payment: payment,
		Attempt: attempt,
	}, nil
}

func (u *PaymentUsecase) latestResult(
	ctx context.Context,
	p *domain.Payment,
) (*CreatePaymentResult, error) {
	// The initial mock store returns the first attempt by deterministic ID lookup
	// through a helper extension.
	type lister interface {
		ListAttempts(context.Context, string) ([]*domain.PaymentAttempt, error)
	}
	l, ok := u.store.(lister)
	if !ok {
		return &CreatePaymentResult{Payment: p}, nil
	}

	attempts, err := l.ListAttempts(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if len(attempts) == 0 {
		return &CreatePaymentResult{Payment: p}, nil
	}

	return &CreatePaymentResult{
		Payment: p,
		Attempt: attempts[len(attempts)-1],
	}, nil
}

func (u *PaymentUsecase) Get(ctx context.Context, id string) (*CreatePaymentResult, error) {
	p, err := u.store.GetPaymentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return u.latestResult(ctx, p)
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
	if event.Amount != attemptAmount(ctx, u.store, attempt) {
		return fmt.Errorf("webhook amount mismatch")
	}

	paymentForValidation, err := u.store.GetPaymentByID(ctx, attempt.PaymentID)
	if err != nil {
		return err
	}
	if event.Currency != "" &&
		!strings.EqualFold(event.Currency, paymentForValidation.Currency) {
		return fmt.Errorf("webhook currency mismatch")
	}
	if event.PaymentID != "" && event.PaymentID != attempt.PaymentID {
		return fmt.Errorf("webhook payment mismatch")
	}

	inserted, err := u.store.SaveWebhookEvent(ctx, event)
	if err != nil {
		return err
	}
	if !inserted {
		return nil
	}
	if attempt.Status == domain.AttemptStatusSucceeded {
		return nil
	}

	attempt.Status = event.Status
	attempt.PaidAt = event.PaidAt
	attempt.UpdatedAt = time.Now().UTC()
	if err := u.store.UpdateAttempt(ctx, attempt); err != nil {
		return err
	}

	payment, err := u.store.GetPaymentByID(ctx, attempt.PaymentID)
	if err != nil {
		return err
	}
	switch event.Status {
	case domain.AttemptStatusSucceeded:
		payment.Status = domain.PaymentStatusSucceeded
		payment.PaidAt = event.PaidAt
	case domain.AttemptStatusFailed:
		payment.Status = domain.PaymentStatusFailed
	case domain.AttemptStatusExpired:
		payment.Status = domain.PaymentStatusExpired
	case domain.AttemptStatusCancelled:
		payment.Status = domain.PaymentStatusCancelled
	}
	payment.UpdatedAt = time.Now().UTC()
	return u.store.UpdatePayment(ctx, payment)
}

func attemptAmount(
	ctx context.Context,
	s repository.PaymentStore,
	a *domain.PaymentAttempt,
) int64 {
	p, e := s.GetPaymentByID(ctx, a.PaymentID)
	if e != nil {
		return -1
	}
	return p.Amount
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
