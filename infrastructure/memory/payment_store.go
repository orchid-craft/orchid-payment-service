package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/repository"
)

// PaymentStore is a concurrency-safe in-memory implementation for local development and tests only.
type PaymentStore struct {
	mu           sync.RWMutex
	payments     map[string]*domain.Payment
	invoiceIndex map[string]string
	attempts     map[string]*domain.PaymentAttempt
	providerRefs map[string]string
	events       map[string]struct{}
}

func NewPaymentStore() *PaymentStore {
	return &PaymentStore{
		payments:     map[string]*domain.Payment{},
		invoiceIndex: map[string]string{},
		attempts:     map[string]*domain.PaymentAttempt{},
		providerRefs: map[string]string{},
		events:       map[string]struct{}{},
	}
}

func (s *PaymentStore) CreatePayment(_ context.Context, p *domain.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.invoiceIndex[p.InvoiceID]; ok {
		return fmt.Errorf("payment for invoice already exists")
	}

	cp := *p
	s.payments[p.ID] = &cp
	s.invoiceIndex[p.InvoiceID] = p.ID
	return nil
}

func (s *PaymentStore) GetPaymentByID(
	_ context.Context,
	id string,
) (*domain.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.payments[id]
	if !ok {
		return nil, repository.ErrNotFound
	}

	cp := *p
	return &cp, nil
}

func (s *PaymentStore) GetPaymentByInvoiceID(
	_ context.Context,
	id string,
) (*domain.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pid, ok := s.invoiceIndex[id]
	if !ok {
		return nil, repository.ErrNotFound
	}

	cp := *s.payments[pid]
	return &cp, nil
}

func (s *PaymentStore) CreateAttempt(
	_ context.Context,
	a *domain.PaymentAttempt,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.payments[a.PaymentID]; !ok {
		return repository.ErrNotFound
	}
	for _, v := range s.attempts {
		if v.IdempotencyKey == a.IdempotencyKey {
			return fmt.Errorf("attempt idempotency key already exists")
		}
	}

	cp := *a
	s.attempts[a.ID] = &cp
	return nil
}

func (s *PaymentStore) GetAttemptByID(
	_ context.Context,
	id string,
) (*domain.PaymentAttempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	a, ok := s.attempts[id]
	if !ok {
		return nil, repository.ErrNotFound
	}

	cp := *a
	return &cp, nil
}

func (s *PaymentStore) GetAttemptByProviderReference(
	_ context.Context,
	provider string,
	ref string,
) (*domain.PaymentAttempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.providerRefs[provider+":"+ref]
	if !ok {
		return nil, repository.ErrNotFound
	}

	cp := *s.attempts[id]
	return &cp, nil
}

func (s *PaymentStore) UpdateAttempt(
	_ context.Context,
	a *domain.PaymentAttempt,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.attempts[a.ID]; !ok {
		return repository.ErrNotFound
	}

	cp := *a
	s.attempts[a.ID] = &cp
	if a.ProviderReference != "" {
		s.providerRefs[a.Provider+":"+a.ProviderReference] = a.ID
	}
	return nil
}

func (s *PaymentStore) UpdatePayment(
	_ context.Context,
	p *domain.Payment,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.payments[p.ID]; !ok {
		return repository.ErrNotFound
	}

	cp := *p
	s.payments[p.ID] = &cp
	return nil
}

func (s *PaymentStore) SaveWebhookEvent(
	_ context.Context,
	e *domain.PaymentEvent,
) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := e.Provider + ":" + e.EventID
	if _, ok := s.events[key]; ok {
		return false, nil
	}

	s.events[key] = struct{}{}
	return true, nil
}

func (s *PaymentStore) ListAttempts(
	_ context.Context,
	paymentID string,
) ([]*domain.PaymentAttempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := []*domain.PaymentAttempt{}
	for _, a := range s.attempts {
		if a.PaymentID == paymentID {
			cp := *a
			out = append(out, &cp)
		}
	}
	return out, nil
}
