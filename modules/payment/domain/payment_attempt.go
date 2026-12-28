package domain

import "time"

type PaymentAttempt struct {
	ID                string        `json:"id"`
	PaymentID         string        `json:"payment_id"`
	AttemptNumber     uint          `json:"attempt_number"`
	Provider          string        `json:"provider"`
	ProviderReference string        `json:"provider_reference"`
	IdempotencyKey    string        `json:"idempotency_key"`
	Method            PaymentMethod `json:"method"`
	Status            AttemptStatus `json:"status"`
	PaymentURL        string        `json:"payment_url,omitempty"`
	QRCode            string        `json:"qr_code,omitempty"`
	AccountNumber     string        `json:"account_number,omitempty"`
	ExpiresAt         *time.Time    `json:"expires_at,omitempty"`
	PaidAt            *time.Time    `json:"paid_at,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}
