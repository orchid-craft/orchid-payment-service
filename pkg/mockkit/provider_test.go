package mockkit_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/doku"
	"github.com/orchid-craft/orchid-payment-service/pkg/midtrans"
	"github.com/orchid-craft/orchid-payment-service/pkg/xendit"
)

func TestProviderSpecificMockAdapters(t *testing.T) {
	cases := []struct {
		name     string
		provider port.Provider
		header   string
		token    string
		prefix   string
	}{
		{"xendit", xendit.New("x-token"), "X-Xendit-Callback-Token", "x-token", "xnd-"},
		{"midtrans", midtrans.New("m-token"), "X-Midtrans-Mock-Signature", "m-token", "mdt-"},
		{"doku", doku.New("d-token"), "X-DOKU-Mock-Signature", "d-token", "dku-"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			created, err := tc.provider.CreatePayment(context.Background(), port.CreatePaymentRequest{
				PaymentID: "payment-1", AttemptID: "attempt-1", Amount: 12000,
				Currency: "IDR", Method: domain.PaymentMethodQRIS,
				ExpiresAt: time.Now().Add(time.Hour),
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(created.ProviderReference) < len(tc.prefix) || created.ProviderReference[:len(tc.prefix)] != tc.prefix {
				t.Fatalf("unexpected reference: %s", created.ProviderReference)
			}
			if created.QRCode == "" || created.PaymentURL == "" {
				t.Fatal("expected mock QR and payment URL")
			}
			body, _ := json.Marshal(domain.PaymentEvent{EventID: "event-1", Provider: tc.name, ProviderReference: created.ProviderReference, PaymentID: "payment-1", Status: domain.AttemptStatusSucceeded, Amount: 12000, Currency: "IDR"})
			event, err := tc.provider.ParseWebhook(context.Background(), port.WebhookRequest{Headers: map[string]string{tc.header: tc.token}, Body: body})
			if err != nil {
				t.Fatal(err)
			}
			if event.Provider != tc.name || event.Status != domain.AttemptStatusSucceeded {
				t.Fatalf("unexpected event: %+v", event)
			}
			if _, err := tc.provider.ParseWebhook(context.Background(), port.WebhookRequest{Headers: map[string]string{tc.header: "wrong"}, Body: body}); err == nil {
				t.Fatal("expected invalid mock token error")
			}
		})
	}
}
