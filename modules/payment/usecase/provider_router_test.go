package usecase

import (
	"testing"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/mock"
)

func TestProviderRouterResolveConfiguredProvider(t *testing.T) {
	provider := mock.Provider{}
	router, err := NewProviderRouter(
		map[ProviderName]port.Provider{
			"xendit": provider,
		},
		map[domain.PaymentMethod]ProviderName{
			domain.PaymentMethodQRIS: "xendit",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	name, got, err := router.Resolve(domain.PaymentMethodQRIS)
	if err != nil {
		t.Fatal(err)
	}
	if name != ProviderXendit {
		t.Fatalf("provider name = %q", name)
	}
	if _, ok := got.(mock.Provider); !ok {
		t.Fatalf("unexpected provider type %T", got)
	}
}

func TestProviderRouterRejectsMissingRoute(t *testing.T) {
	_, err := NewProviderRouter(
		map[ProviderName]port.Provider{},
		map[domain.PaymentMethod]ProviderName{
			domain.PaymentMethodQRIS: "xendit",
		},
	)
	if err == nil {
		t.Fatal("expected missing provider registration error")
	}
}
