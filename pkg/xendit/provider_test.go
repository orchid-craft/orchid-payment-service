package xendit_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/xendit"
)

func TestXenditEWalletMockCreateAndGetPayment(t *testing.T) {
	provider := xendit.New(
		xendit.Config{
			CallbackToken:  "secret-token",
			EWalletChannel: "DANA",
		},
	)

	created, err := provider.CreatePayment(
		context.Background(),
		port.CreatePaymentRequest{
			PaymentID: "payment-1",
			AttemptID: "attempt-1",
			Amount:    25000,
			Currency:  "IDR",
			Method:    domain.PaymentMethodEWallet,
			ExpiresAt: time.Now().Add(time.Hour),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.ProviderReference, "xnd-") {
		t.Fatalf(
			"unexpected provider reference: %s",
			created.ProviderReference,
		)
	}
	if !strings.HasSuffix(created.PaymentURL, "/ewallet/attempt-1") {
		t.Fatalf("unexpected payment URL: %s", created.PaymentURL)
	}
	if created.Status != domain.AttemptStatusPending {
		t.Fatalf("unexpected status: %s", created.Status)
	}

	inquiry, err := provider.GetPayment(
		context.Background(),
		port.GetPaymentRequest{
			ProviderReference: created.ProviderReference,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if inquiry.Status != domain.AttemptStatusPending {
		t.Fatalf("unexpected inquiry status: %s", inquiry.Status)
	}

	_, err = provider.GetPayment(
		context.Background(),
		port.GetPaymentRequest{
			ProviderReference: "mdt-attempt-1",
		},
	)
	if err == nil {
		t.Fatal("expected reference from another provider to be rejected")
	}
}
