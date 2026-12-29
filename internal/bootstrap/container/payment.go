package container

import (
	"fmt"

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
		return nil, fmt.Errorf("invalid payment configuration: %w", err)
	}

	router, err := usecase.NewProviderRouter(providers, cfg.Routing)
	if err != nil {
		return nil, fmt.Errorf("initialize payment provider router: %w", err)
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
// configuration using the mock provider adapters.
func NewDefaultPaymentDependencies() (*PaymentDependencies, error) {
	cfg := config.LoadPaymentConfigFromEnv()
	providers := map[usecase.ProviderName]port.Provider{
		usecase.ProviderXendit: xendit.New(
			xendit.Config{
				SecretKey: common.GetEnvWithDefault(
					"XENDIT_SECRET_KEY",
					"",
				),
				CallbackToken: common.GetEnvWithDefault(
					"XENDIT_CALLBACK_TOKEN",
					common.GetEnvWithDefault(
						"XENDIT_MOCK_WEBHOOK_TOKEN",
						"xendit-local-token",
					),
				),
				BaseURL: common.GetEnvWithDefault(
					"XENDIT_BASE_URL",
					"https://api.xendit.co",
				),
				Country: common.GetEnvWithDefault(
					"XENDIT_COUNTRY",
					"ID",
				),
				EWalletChannel: common.GetEnvWithDefault(
					"XENDIT_EWALLET_CHANNEL",
					"OVO,DANA,GOPAY,SHOPEEPAY,LINKAJA",
				),
			},
		),
		usecase.ProviderMidtrans: midtrans.New(
			common.GetEnvWithDefault(
				"MIDTRANS_MOCK_WEBHOOK_TOKEN",
				"midtrans-local-token",
			),
		),
		usecase.ProviderDOKU: doku.New(
			common.GetEnvWithDefault(
				"DOKU_MOCK_WEBHOOK_TOKEN",
				"doku-local-token",
			),
		),
		usecase.ProviderMock: mock.Provider{
			Name: "mock",
			WebhookToken: common.GetEnvWithDefault(
				"MOCK_WEBHOOK_TOKEN",
				"local-mock-token",
			),
		},
	}
	return NewPaymentDependencies(cfg, providers)
}
