package container

import (
	"github.com/orchid-craft/orchid-payment-service/config"
	"github.com/orchid-craft/orchid-payment-service/infrastructure/memory"
	"github.com/orchid-craft/orchid-payment-service/internal/common"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/repository"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/usecase"
	"github.com/orchid-craft/orchid-payment-service/pkg/doku"
	"github.com/orchid-craft/orchid-payment-service/pkg/midtrans"
	"github.com/orchid-craft/orchid-payment-service/pkg/mock"
	"github.com/orchid-craft/orchid-payment-service/pkg/xendit"
)

type PaymentDependencies struct {
	Providers map[usecase.ProviderName]port.Provider
	Router    *usecase.ProviderRouter
	Store     repository.PaymentStore
	Usecase   *usecase.PaymentUsecase
}

// NewPaymentDependencies validates configuration and wires provider adapters,
// store, router, and payment use case.
func NewPaymentDependencies(
	cfg config.PaymentConfig,
	providers map[usecase.ProviderName]port.Provider,
) (*PaymentDependencies, error) {
	if err := cfg.Validate(); err != nil {
		return nil, newInvalidPaymentConfigError(err)
	}

	router, err := usecase.NewProviderRouter(providers, cfg.Routing)
	if err != nil {
		return nil, newInitPaymentRouterError(err)
	}

	store := memory.NewPaymentStore()
	paymentUsecase := usecase.NewPaymentUsecase(
		store,
		router,
		cfg.DefaultCurrency,
	)
	return &PaymentDependencies{
		Providers: providers,
		Router:    router,
		Store:     store,
		Usecase:   paymentUsecase,
	}, nil
}

// NewDefaultPaymentDependencies builds payment dependencies from environment
// configuration using the configured provider adapters.
func NewDefaultPaymentDependencies() (*PaymentDependencies, error) {
	cfg := config.LoadPaymentConfigFromEnv()
	return NewPaymentDependencies(cfg, defaultPaymentProviders())
}

func defaultPaymentProviders() map[usecase.ProviderName]port.Provider {
	return map[usecase.ProviderName]port.Provider{
		usecase.ProviderXendit:   newXenditProvider(),
		usecase.ProviderMidtrans: newMidtransProvider(),
		usecase.ProviderDOKU:     newDOKUProvider(),
		usecase.ProviderMock:     newMockProvider(),
	}
}

func newXenditProvider() port.Provider {
	return xendit.New(
		xendit.Config{
			SecretKey: common.GetEnvWithDefault(
				envXenditSecretKey,
				"",
			),
			CallbackToken: common.GetEnvWithDefault(
				envXenditCallbackToken,
				common.GetEnvWithDefault(
					envXenditMockWebhookToken,
					defaultXenditCallbackToken,
				),
			),
			BaseURL: common.GetEnvWithDefault(
				envXenditBaseURL,
				defaultXenditBaseURL,
			),
			Country: common.GetEnvWithDefault(
				envXenditCountry,
				defaultXenditCountry,
			),
			EWalletChannel: common.GetEnvWithDefault(
				envXenditEWalletChannel,
				defaultXenditEWalletChannel,
			),
		},
	)
}

func newMidtransProvider() port.Provider {
	return midtrans.New(
		common.GetEnvWithDefault(
			envMidtransMockWebhookToken,
			defaultMidtransWebhookToken,
		),
	)
}

func newDOKUProvider() port.Provider {
	return doku.New(
		common.GetEnvWithDefault(
			envDOKUMockWebhookToken,
			defaultDOKUWebhookToken,
		),
	)
}

func newMockProvider() port.Provider {
	return mock.Provider{
		Name: string(usecase.ProviderMock),
		WebhookToken: common.GetEnvWithDefault(
			envMockWebhookToken,
			defaultMockWebhookToken,
		),
	}
}
