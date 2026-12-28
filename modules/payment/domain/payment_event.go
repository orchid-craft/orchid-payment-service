package domain

import "time"

type PaymentEvent struct {
	EventID           string        `json:"event_id"`
	Provider          string        `json:"provider"`
	ProviderReference string        `json:"provider_reference"`
	PaymentID         string        `json:"payment_id"`
	Status            AttemptStatus `json:"status"`
	Amount            int64         `json:"amount"`
	Currency          string        `json:"currency"`
	PaidAt            *time.Time    `json:"paid_at,omitempty"`
}
