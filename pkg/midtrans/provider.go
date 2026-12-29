// Package midtrans provides a Midtrans-shaped mock adapter. No Midtrans API is
// called.
package midtrans

import (
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/mockkit"
)

type Provider struct{ mockkit.Provider }

func New(webhookToken string) Provider {
	return Provider{
		Provider: mockkit.Provider{
			Name:              providerName,
			WebhookHeader:     webhookHeader,
			WebhookToken:      webhookToken,
			ReferencePrefix:   referencePrefix,
			CheckoutBaseURL:   checkoutBaseURL,
			VirtualAccountTag: virtualAccountTag,
		},
	}
}

var _ port.Provider = Provider{}
