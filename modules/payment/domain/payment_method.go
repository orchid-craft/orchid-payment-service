package domain

type PaymentMethod string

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
		return newUnsupportedPaymentMethodError(m)
	}
}
