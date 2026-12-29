package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/usecase"
)

type ProviderConfig struct {
	Enabled bool
}

type PaymentConfig struct {
	DefaultCurrency string
	Providers       map[usecase.ProviderName]ProviderConfig
	Routing         map[domain.PaymentMethod]usecase.ProviderName
}

func (c PaymentConfig) Validate() error {
	if strings.TrimSpace(c.DefaultCurrency) == "" {
		return fmt.Errorf("payment default currency is required")
	}
	if len(c.Routing) == 0 {
		return fmt.Errorf("payment routing must configure at least one method")
	}

	for method, provider := range c.Routing {
		if err := method.Validate(); err != nil {
			return err
		}

		providerCfg, ok := c.Providers[provider]
		if !ok {
			return fmt.Errorf(
				"payment method %s references unknown provider %q",
				method,
				provider,
			)
		}
		if !providerCfg.Enabled {
			return fmt.Errorf(
				"payment method %s references disabled provider %q",
				method,
				provider,
			)
		}
	}
	return nil
}

// LoadPaymentConfigFromEnv builds PaymentConfig from environment variables.
func LoadPaymentConfigFromEnv() PaymentConfig {
	providers := map[usecase.ProviderName]ProviderConfig{
		usecase.ProviderXendit: {
			Enabled: true,
		},
		usecase.ProviderMidtrans: {
			Enabled: true,
		},
		usecase.ProviderDOKU: {
			Enabled: true,
		},
		usecase.ProviderMock: {
			Enabled: true,
		},
	}
	return PaymentConfig{
		DefaultCurrency: envOrDefault(
			"PAYMENT_DEFAULT_CURRENCY",
			"IDR",
		),
		Providers: providers,
		Routing: map[domain.PaymentMethod]usecase.ProviderName{
			domain.PaymentMethodQRIS:    routeFromEnv("QRIS", "xendit"),
			domain.PaymentMethodVA:      routeFromEnv("VA", "midtrans"),
			domain.PaymentMethodCC:      routeFromEnv("CC", "doku"),
			domain.PaymentMethodKKI:     routeFromEnv("KKI", "xendit"),
			domain.PaymentMethodBPD:     routeFromEnv("BPD", "midtrans"),
			domain.PaymentMethodEWallet: routeFromEnv("EWALLET", "xendit"),
		},
	}
}

func routeFromEnv(method, fallback string) usecase.ProviderName {
	value := strings.ToLower(
		strings.TrimSpace(
			os.Getenv("PAYMENT_ROUTE_" + method),
		),
	)
	if value == "" {
		value = fallback
	}
	return usecase.ProviderName(value)
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
