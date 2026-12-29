package config

import (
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
		return ErrPaymentDefaultCurrencyRequired
	}
	if len(c.Routing) == 0 {
		return ErrPaymentRoutingRequired
	}

	for method, provider := range c.Routing {
		if err := method.Validate(); err != nil {
			return err
		}

		providerCfg, ok := c.Providers[provider]
		if !ok {
			return newPaymentRouteUnknownProviderError(method, provider)
		}
		if !providerCfg.Enabled {
			return newPaymentRouteDisabledProviderError(method, provider)
		}
	}
	return nil
}

// LoadPaymentConfigFromEnv builds PaymentConfig from environment variables.
func LoadPaymentConfigFromEnv() PaymentConfig {
	return PaymentConfig{
		DefaultCurrency: envOrDefault(
			envPaymentDefaultCurrency,
			defaultPaymentCurrency,
		),
		Providers: defaultProviderConfigs(),
		Routing:   defaultRoutingFromEnv(),
	}
}

func defaultProviderConfigs() map[usecase.ProviderName]ProviderConfig {
	return map[usecase.ProviderName]ProviderConfig{
		usecase.ProviderXendit:   {Enabled: true},
		usecase.ProviderMidtrans: {Enabled: true},
		usecase.ProviderDOKU:     {Enabled: true},
		usecase.ProviderMock:     {Enabled: true},
	}
}

func defaultRoutingFromEnv() map[domain.PaymentMethod]usecase.ProviderName {
	return map[domain.PaymentMethod]usecase.ProviderName{
		domain.PaymentMethodQRIS: routeFromEnv(
			domain.PaymentMethodQRIS,
			usecase.ProviderXendit,
		),
		domain.PaymentMethodVA: routeFromEnv(
			domain.PaymentMethodVA,
			usecase.ProviderMidtrans,
		),
		domain.PaymentMethodCC: routeFromEnv(
			domain.PaymentMethodCC,
			usecase.ProviderDOKU,
		),
		domain.PaymentMethodKKI: routeFromEnv(
			domain.PaymentMethodKKI,
			usecase.ProviderXendit,
		),
		domain.PaymentMethodBPD: routeFromEnv(
			domain.PaymentMethodBPD,
			usecase.ProviderMidtrans,
		),
		domain.PaymentMethodEWallet: routeFromEnv(
			domain.PaymentMethodEWallet,
			usecase.ProviderXendit,
		),
	}
}

func routeFromEnv(
	method domain.PaymentMethod,
	fallback usecase.ProviderName,
) usecase.ProviderName {
	key := envPaymentRoutePrefix + string(method)
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return usecase.ProviderName(value)
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
