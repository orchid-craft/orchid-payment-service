package domain

import (
	"errors"
	"time"
)

var ErrPaymentAlreadySucceeded = errors.New("payment has already succeeded")

type Payment struct {
	ID        string        `json:"id"`
	InvoiceID string        `json:"invoice_id"`
	Amount    int64         `json:"amount"`
	Currency  string        `json:"currency"`
	Method    PaymentMethod `json:"method"`
	Status    PaymentStatus `json:"status"`
	PaidAt    *time.Time    `json:"paid_at,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

func (p Payment) Validate() error {
	if p.ID == "" || p.InvoiceID == "" {
		return errors.New("payment ID and invoice ID are required")
	}
	if p.Amount <= 0 {
		return errors.New("payment amount must be greater than zero")
	}
	if len(p.Currency) != 3 {
		return errors.New("currency must be a three-letter code")
	}
	if err := p.Method.Validate(); err != nil {
		return err
	}
	return nil
}
