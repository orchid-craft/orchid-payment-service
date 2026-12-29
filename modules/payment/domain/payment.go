package domain

import "time"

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
		return ErrPaymentIDRequired
	}
	if p.Amount <= 0 {
		return ErrPaymentAmountInvalid
	}
	if len(p.Currency) != 3 {
		return ErrPaymentCurrencyInvalid
	}
	if err := p.Method.Validate(); err != nil {
		return err
	}
	return nil
}
