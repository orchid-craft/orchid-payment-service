package domain

import "fmt"

type PaymentMethod string

const (
	// PaymentMethodQRIS is payment via QRIS QR code.
	PaymentMethodQRIS PaymentMethod = "QRIS"
	// PaymentMethodVA is payment via virtual account.
	PaymentMethodVA PaymentMethod = "VA"
	// PaymentMethodCC is payment via credit card.
	PaymentMethodCC PaymentMethod = "CC"
	// PaymentMethodKKI is payment via kartu kredit installment.
	PaymentMethodKKI PaymentMethod = "KKI"
	// PaymentMethodBPD is payment via bank pembangunan daerah.
	PaymentMethodBPD PaymentMethod = "BPD"
	// PaymentMethodEWallet is payment via e-wallet.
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
