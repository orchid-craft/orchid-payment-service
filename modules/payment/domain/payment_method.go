package domain

import "fmt"

type PaymentMethod string

const (
	PaymentMethodQRIS PaymentMethod = "QRIS"
	PaymentMethodVA   PaymentMethod = "VA"
	PaymentMethodCC   PaymentMethod = "CC"
	PaymentMethodKKI  PaymentMethod = "KKI"
	PaymentMethodBPD  PaymentMethod = "BPD"
)

func (m PaymentMethod) Validate() error {
	switch m {
	case PaymentMethodQRIS, PaymentMethodVA, PaymentMethodCC, PaymentMethodKKI, PaymentMethodBPD:
		return nil
	default:
		return fmt.Errorf("unsupported payment method %q", m)
	}
}
