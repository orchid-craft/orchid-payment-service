package domain

import "fmt"

type PaymentMethod string

// Supported payment method codes.
const (
	PaymentMethodQRIS    PaymentMethod = "QRIS"
	PaymentMethodVA      PaymentMethod = "VA"
	PaymentMethodCC      PaymentMethod = "CC"
	PaymentMethodKKI     PaymentMethod = "KKI"
	PaymentMethodBPD     PaymentMethod = "BPD"
	PaymentMethodEWallet PaymentMethod = "EWALLET"
)

func (m PaymentMethod) Validate() error {
	switch m {
	case PaymentMethodQRIS,
		PaymentMethodVA,
		PaymentMethodCC,
		PaymentMethodKKI,
		PaymentMethodBPD,
		PaymentMethodEWallet:
		return nil
	default:
		return fmt.Errorf("unsupported payment method %q", m)
	}
}
