package config

import (
	"testing"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/usecase"
)

func TestPaymentConfigValidate(t *testing.T) {
	cfg := PaymentConfig{
		DefaultCurrency: "IDR",
		Providers: map[usecase.ProviderName]ProviderConfig{
			usecase.ProviderXendit:   {Enabled: true},
			usecase.ProviderMidtrans: {Enabled: true},
		},
		Routing: map[domain.PaymentMethod]usecase.ProviderName{
			domain.PaymentMethodQRIS: usecase.ProviderXendit,
			domain.PaymentMethodVA:   usecase.ProviderMidtrans,
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}

func TestPaymentConfigRejectsDisabledProviderRoute(t *testing.T) {
	cfg := PaymentConfig{
		DefaultCurrency: "IDR",
		Providers: map[usecase.ProviderName]ProviderConfig{
			usecase.ProviderXendit: {Enabled: false},
		},
		Routing: map[domain.PaymentMethod]usecase.ProviderName{
			domain.PaymentMethodQRIS: usecase.ProviderXendit,
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected disabled provider route to be rejected")
	}
}
