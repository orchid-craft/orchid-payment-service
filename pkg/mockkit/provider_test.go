package mockkit_test

import (
	"context"
	"encoding/json"
	"strings"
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
		{
			name: "xendit",
			provider: xendit.New(
				xendit.Config{
					CallbackToken: "x-token",
				},
			),
			header: "X-Xendit-Callback-Token",
			token:  "x-token",
			prefix: "xnd-",
		},
		{
			name:     "midtrans",
			provider: midtrans.New("m-token"),
			header:   "X-Midtrans-Mock-Signature",
			token:    "m-token",
			prefix:   "mdt-",
		},
		{
			name:     "doku",
			provider: doku.New("d-token"),
			header:   "X-DOKU-Mock-Signature",
			token:    "d-token",
			prefix:   "dku-",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			created, err := tc.provider.CreatePayment(
				context.Background(),
				port.CreatePaymentRequest{
					PaymentID: "payment-1",
					AttemptID: "attempt-1",
					Amount:    12000,
					Currency:  "IDR",
					Method:    domain.PaymentMethodQRIS,
					ExpiresAt: time.Now().Add(time.Hour),
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			if len(created.ProviderReference) < len(tc.prefix) ||
				created.ProviderReference[:len(tc.prefix)] != tc.prefix {
				t.Fatalf("unexpected reference: %s", created.ProviderReference)
			}
			if created.QRCode == "" || created.PaymentURL == "" {
				t.Fatal("expected mock QR and payment URL")
			}

			eWallet, err := tc.provider.CreatePayment(
				context.Background(),
				port.CreatePaymentRequest{
					PaymentID: "payment-2",
					AttemptID: "attempt-2",
					Amount:    25000,
					Currency:  "IDR",
					Method:    domain.PaymentMethodEWallet,
					ExpiresAt: time.Now().Add(time.Hour),
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(eWallet.PaymentURL, "/ewallet/attempt-2") {
				t.Fatalf("unexpected e-wallet payment URL: %s", eWallet.PaymentURL)
			}
			if eWallet.Status != domain.AttemptStatusPending {
				t.Fatalf("unexpected e-wallet status: %s", eWallet.Status)
			}

			body, _ := json.Marshal(domain.PaymentEvent{
				EventID:           "event-1",
				Provider:          tc.name,
				ProviderReference: created.ProviderReference,
				PaymentID:         "payment-1",
				Status:            domain.AttemptStatusSucceeded,
				Amount:            12000,
				Currency:          "IDR",
			})
			event, err := tc.provider.ParseWebhook(
				context.Background(),
				port.WebhookRequest{
					Headers: map[string]string{
						tc.header: tc.token,
					},
					Body: body,
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if event.Provider != tc.name || event.Status != domain.AttemptStatusSucceeded {
				t.Fatalf("unexpected event: %+v", event)
			}

			_, err = tc.provider.ParseWebhook(
				context.Background(),
				port.WebhookRequest{
					Headers: map[string]string{
						tc.header: "wrong",
					},
					Body: body,
				},
			)
			if err == nil {
				t.Fatal("expected invalid mock token error")
			}
		})
	}
}
