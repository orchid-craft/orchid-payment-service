// Package doku provides a DOKU-shaped mock adapter. No DOKU API is called.
package doku

import (
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/mockkit"
)

type Provider struct{ mockkit.Provider }

func New(webhookToken string) Provider {
	return Provider{
		Provider: mockkit.Provider{
			Name:              "doku",
			WebhookHeader:     "X-DOKU-Mock-Signature",
			WebhookToken:      webhookToken,
			ReferencePrefix:   "dku",
			CheckoutBaseURL:   "https://mock-doku.local",
			VirtualAccountTag: "DKU",
		},
	}
}

var _ port.Provider = Provider{}
