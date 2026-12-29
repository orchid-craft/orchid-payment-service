package xendit_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/xendit"
)

func TestXenditSessionCreateAndGetPayment(t *testing.T) {
	var createdBody map[string]any
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				user, password, ok := r.BasicAuth()
				if !ok || user != "xnd_test" || password != "" {
					t.Fatalf("unexpected basic auth: %q %q %v", user, password, ok)
				}

				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/sessions":
					if err := json.NewDecoder(r.Body).Decode(&createdBody); err != nil {
						t.Fatal(err)
					}
					_, _ = w.Write(
						[]byte(
							`{
								"payment_session_id": "ps-123",
								"status": "ACTIVE",
								"payment_link_url": "https://checkout.xendit.test/ps-123",
								"amount": 25000,
								"currency": "IDR",
								"expires_at": "2026-12-29T17:00:00Z",
								"created": "2026-12-29T16:30:00Z",
								"updated": "2026-12-29T16:30:00Z"
							}`,
						),
					)
				case r.Method == http.MethodGet &&
					r.URL.Path == "/sessions/ps-123":
					_, _ = w.Write(
						[]byte(
							`{
								"payment_session_id": "ps-123",
								"status": "COMPLETED",
								"payment_link_url": "https://checkout.xendit.test/ps-123",
								"amount": 25000,
								"currency": "IDR",
								"updated": "2026-12-29T16:35:00Z"
							}`,
						),
					)
				default:
					http.NotFound(w, r)
				}
			},
		),
	)
	defer server.Close()

	provider := xendit.New(
		xendit.Config{
			SecretKey:      "xnd_test",
			BaseURL:        server.URL,
			CallbackToken:  "callback-token",
			EWalletChannel: "OVO,DANA",
		},
	)

	created, err := provider.CreatePayment(
		context.Background(),
		port.CreatePaymentRequest{
			PaymentID:     "payment-1",
			AttemptID:     "attempt-1",
			InvoiceNumber: "INV-001",
			Amount:        25000,
			Currency:      "IDR",
			Method:        domain.PaymentMethodEWallet,
			Customer: port.Customer{
				Name:  "Demo User",
				Email: "demo@example.test",
				Phone: "08123456789",
			},
			ExpiresAt: time.Date(
				2026,
				12,
				29,
				17,
				0,
				0,
				0,
				time.UTC,
			),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if created.ProviderReference != "ps-123" {
		t.Fatalf("unexpected reference: %s", created.ProviderReference)
	}
	if created.PaymentURL != "https://checkout.xendit.test/ps-123" {
		t.Fatalf("unexpected payment URL: %s", created.PaymentURL)
	}
	if created.Status != domain.AttemptStatusPending {
		t.Fatalf("unexpected status: %s", created.Status)
	}
	if createdBody["session_type"] != "PAY" ||
		createdBody["mode"] != "PAYMENT_LINK" ||
		createdBody["reference_id"] != "attempt-1" {
		t.Fatalf("unexpected request body: %+v", createdBody)
	}
	channels, ok := createdBody["allowed_payment_channels"].([]any)
	if !ok || len(channels) != 2 {
		t.Fatalf("unexpected allowed channels: %+v", createdBody)
	}

	inquiry, err := provider.GetPayment(
		context.Background(),
		port.GetPaymentRequest{
			ProviderReference: "ps-123",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if inquiry.Status != domain.AttemptStatusSucceeded {
		t.Fatalf("unexpected inquiry status: %s", inquiry.Status)
	}
	if inquiry.PaidAt == nil {
		t.Fatal("expected paid_at to be populated")
	}
}

func TestXenditSessionWebhook(t *testing.T) {
	provider := xendit.New(
		xendit.Config{
			SecretKey:     "xnd_test",
			CallbackToken: "callback-token",
		},
	)

	body := []byte(
		`{
			"event": "payment_session.completed",
			"created": "2026-12-29T16:40:00Z",
			"data": {
				"payment_session_id": "ps-123",
				"status": "COMPLETED",
				"payment_id": "py-456",
				"amount": 25000,
				"currency": "IDR",
				"updated": "2026-12-29T16:40:00Z"
			}
		}`,
	)
	event, err := provider.ParseWebhook(
		context.Background(),
		port.WebhookRequest{
			Headers: map[string]string{
				"X-Callback-Token": "callback-token",
			},
			Body: body,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if event.Provider != "xendit" ||
		event.ProviderReference != "ps-123" ||
		event.Status != domain.AttemptStatusSucceeded ||
		event.Amount != 25000 ||
		event.Currency != "IDR" {
		t.Fatalf("unexpected event: %+v", event)
	}
	if event.PaidAt == nil {
		t.Fatal("expected paid_at to be populated")
	}

	_, err = provider.ParseWebhook(
		context.Background(),
		port.WebhookRequest{
			Headers: map[string]string{
				"X-Callback-Token": "wrong-token",
			},
			Body: body,
		},
	)
	if err == nil {
		t.Fatal("expected invalid callback token error")
	}

	expiredBody := []byte(
		`{
			"event": "payment_session.expired",
			"data": {
				"payment_session_id": "ps-123",
				"status": "EXPIRED",
				"amount": 25000,
				"currency": "IDR"
			}
		}`,
	)
	expired, err := provider.ParseWebhook(
		context.Background(),
		port.WebhookRequest{
			Headers: map[string]string{
				"X-Callback-Token": "callback-token",
			},
			Body: expiredBody,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if expired.Status != domain.AttemptStatusExpired {
		t.Fatalf("unexpected expired status: %s", expired.Status)
	}
}

func TestXenditSessionChannelsForQRIS(t *testing.T) {
	var createdBody map[string]any
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&createdBody); err != nil {
					t.Fatal(err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(
					[]byte(
						`{
							"payment_session_id": "ps-qris",
							"status": "ACTIVE",
							"payment_link_url": "https://checkout.xendit.test/ps-qris"
						}`,
					),
				)
			},
		),
	)
	defer server.Close()

	provider := xendit.New(
		xendit.Config{
			SecretKey: "xnd_test",
			BaseURL:   server.URL,
		},
	)
	_, err := provider.CreatePayment(
		context.Background(),
		port.CreatePaymentRequest{
			PaymentID: "payment-qris",
			AttemptID: "attempt-qris",
			Amount:    10000,
			Currency:  "IDR",
			Method:    domain.PaymentMethodQRIS,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	channels, ok := createdBody["allowed_payment_channels"].([]any)
	if !ok || len(channels) != 1 || channels[0] != "QRIS" {
		t.Fatalf("unexpected QRIS channels: %+v", createdBody)
	}
}
