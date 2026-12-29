package usecase

import (
	"strings"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
)

type ProviderName string

type ProviderRouter struct {
	providers map[ProviderName]port.Provider
	routes    map[domain.PaymentMethod]ProviderName
}

func NewProviderRouter(
	providers map[ProviderName]port.Provider,
	routes map[domain.PaymentMethod]ProviderName,
) (*ProviderRouter, error) {
	if len(routes) == 0 {
		return nil, ErrNoPaymentRouteConfigured
	}

	providerCopy, err := normalizeProviders(providers)
	if err != nil {
		return nil, err
	}
	routeCopy, err := normalizeRoutes(routes, providerCopy)
	if err != nil {
		return nil, err
	}

	return &ProviderRouter{
		providers: providerCopy,
		routes:    routeCopy,
	}, nil
}

func normalizeProviders(
	providers map[ProviderName]port.Provider,
) (map[ProviderName]port.Provider, error) {
	normalized := make(map[ProviderName]port.Provider, len(providers))
	for name, provider := range providers {
		providerName := normalizeProviderName(name)
		if providerName == "" || provider == nil {
			return nil, ErrProviderRegistrationInvalid
		}
		normalized[providerName] = provider
	}
	return normalized, nil
}

func normalizeRoutes(
	routes map[domain.PaymentMethod]ProviderName,
	providers map[ProviderName]port.Provider,
) (map[domain.PaymentMethod]ProviderName, error) {
	normalized := make(map[domain.PaymentMethod]ProviderName, len(routes))
	for method, name := range routes {
		if err := method.Validate(); err != nil {
			return nil, err
		}

		providerName := normalizeProviderName(name)
		if _, ok := providers[providerName]; !ok {
			return nil, newProviderUnregisteredForMethodError(method, providerName)
		}
		normalized[method] = providerName
	}
	return normalized, nil
}

func normalizeProviderName(name ProviderName) ProviderName {
	return ProviderName(strings.ToLower(strings.TrimSpace(string(name))))
}

func (r *ProviderRouter) Resolve(
	method domain.PaymentMethod,
) (ProviderName, port.Provider, error) {
	name, ok := r.routes[method]
	if !ok {
		return "", nil, newProviderRouteNotConfiguredError(method)
	}

	provider, ok := r.providers[name]
	if !ok {
		// The constructor validates this invariant; keep the guard for safety.
		return "", nil, newProviderNotRegisteredError(name)
	}

	return name, provider, nil
}

// ResolveProvider resolves a named provider for callbacks belonging to
// historical attempts.
func (r *ProviderRouter) ResolveProvider(
	name ProviderName,
) (port.Provider, error) {
	providerName := normalizeProviderName(name)
	provider, ok := r.providers[providerName]
	if !ok {
		return nil, newProviderNotRegisteredError(providerName)
	}
	return provider, nil
}
