package usecase

import (
	"fmt"
	"strings"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

type ProviderName string

const (
	// ProviderXendit identifies the Xendit payment adapter.
	ProviderXendit ProviderName = "xendit"
	// ProviderMidtrans identifies the Midtrans payment adapter.
	ProviderMidtrans ProviderName = "midtrans"
	// ProviderDOKU identifies the DOKU payment adapter.
	ProviderDOKU ProviderName = "doku"
	// ProviderMock identifies the generic mock payment adapter.
	ProviderMock ProviderName = "mock"
)

type ProviderRouter struct {
	providers map[ProviderName]port.Provider
	routes    map[domain.PaymentMethod]ProviderName
}

func NewProviderRouter(
	providers map[ProviderName]port.Provider,
	routes map[domain.PaymentMethod]ProviderName,
) (*ProviderRouter, error) {
	if len(routes) == 0 {
		return nil, fmt.Errorf("at least one payment method route must be configured")
	}

	providerCopy := make(map[ProviderName]port.Provider, len(providers))
	for name, provider := range providers {
		name = ProviderName(strings.ToLower(strings.TrimSpace(string(name))))
		if name == "" || provider == nil {
			return nil, fmt.Errorf("provider name and implementation are required")
		}
		providerCopy[name] = provider
	}

	routeCopy := make(map[domain.PaymentMethod]ProviderName, len(routes))
	for method, name := range routes {
		if err := method.Validate(); err != nil {
			return nil, err
		}
		name = ProviderName(strings.ToLower(strings.TrimSpace(string(name))))
		if _, ok := providerCopy[name]; !ok {
			return nil, fmt.Errorf(
				"payment method %s references unregistered provider %q",
				method,
				name,
			)
		}
		routeCopy[method] = name
	}

	return &ProviderRouter{
		providers: providerCopy,
		routes:    routeCopy,
	}, nil
}

func (r *ProviderRouter) Resolve(
	method domain.PaymentMethod,
) (ProviderName, port.Provider, error) {
	name, ok := r.routes[method]
	if !ok {
		return "", nil, fmt.Errorf("no provider configured for payment method %s", method)
	}

	provider, ok := r.providers[name]
	if !ok { // Defensive: constructor validates this invariant.
		return "", nil, fmt.Errorf("provider %q is not registered", name)
	}

	return name, provider, nil
}

// ResolveProvider resolves a named provider for callbacks belonging to historical attempts.
func (r *ProviderRouter) ResolveProvider(name ProviderName) (port.Provider, error) {
	name = ProviderName(strings.ToLower(strings.TrimSpace(string(name))))
	provider, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %q is not registered", name)
	}
	return provider, nil
}
