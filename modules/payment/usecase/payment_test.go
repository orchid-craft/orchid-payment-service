package usecase

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/orchid-craft/orchid-payment-service/infrastructure/memory"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/mock"
)

func newTestUC(t *testing.T) (*PaymentUsecase, *memory.PaymentStore) {
	t.Helper()
	store := memory.NewPaymentStore()
	provider := mock.Provider{Name: "mock"}
	router, err := NewProviderRouter(
		map[ProviderName]port.Provider{
			"mock": provider,
		},
		map[domain.PaymentMethod]ProviderName{
			domain.PaymentMethodQRIS: "mock",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	return NewPaymentUsecase(store, router, "IDR"), store
}

func TestCreatePaymentAndWebhook(t *testing.T) {
	ctx := context.Background()
	uc, store := newTestUC(t)
	result, err := uc.Create(
		ctx,
		CreatePaymentCommand{
			InvoiceID:      "inv-1",
			InvoiceNumber:  "INV-1",
			Amount:         125000,
			Method:         domain.PaymentMethodQRIS,
			IdempotencyKey: "idem-1",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Attempt == nil || result.Attempt.ProviderReference == "" {
		t.Fatal("expected mock attempt reference")
	}

	event := domain.PaymentEvent{
		EventID:           "evt-1",
		Provider:          "mock",
		ProviderReference: result.Attempt.ProviderReference,
		PaymentID:         result.Payment.ID,
		Status:            domain.AttemptStatusSucceeded,
		Amount:            125000,
		Currency:          "IDR",
	}
	body, _ := json.Marshal(event)
	req := port.WebhookRequest{
		Headers: map[string]string{
			"X-Mock-Token": "local-mock-token",
		},
		Body: body,
	}
	if err := uc.HandleWebhook(ctx, "mock", req); err != nil {
		t.Fatal(err)
	}

	payment, err := store.GetPaymentByID(ctx, result.Payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != domain.PaymentStatusSucceeded {
		t.Fatalf("status = %s", payment.Status)
	}
	if err := uc.HandleWebhook(ctx, "mock", req); err != nil {
		t.Fatalf("duplicate webhook should be idempotent: %v", err)
	}
}

func TestCreatePaymentRejectsInvalidAmount(t *testing.T) {
	uc, _ := newTestUC(t)
	_, err := uc.Create(
		context.Background(),
		CreatePaymentCommand{
			InvoiceID:      "inv",
			Amount:         0,
			Method:         domain.PaymentMethodQRIS,
			IdempotencyKey: "i",
		},
	)
	if err == nil {
		t.Fatal("expected validation error")
	}
}
