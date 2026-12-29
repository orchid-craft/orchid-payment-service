package domain

import "testing"

func TestPaymentMethodValidate(t *testing.T) {
	validMethods := []PaymentMethod{
		PaymentMethodQRIS,
		PaymentMethodVA,
		PaymentMethodCC,
		PaymentMethodKKI,
		PaymentMethodBPD,
		PaymentMethodEWallet,
	}
	for _, method := range validMethods {
		if err := method.Validate(); err != nil {
			t.Fatalf("expected method %s to be valid: %v", method, err)
		}
	}

	if err := PaymentMethod("UNKNOWN").Validate(); err == nil {
		t.Fatal("expected unknown payment method to be rejected")
	}
}
