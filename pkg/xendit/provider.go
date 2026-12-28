// Package xendit provides a Xendit-shaped mock adapter. No Xendit API is called.
package xendit

import (
	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/pkg/mockkit"
)

type Provider struct{ mockkit.Provider }

func New(webhookToken string) Provider {
	return Provider{
		Provider: mockkit.Provider{
			Name:              "xendit",
			WebhookHeader:     "X-Xendit-Callback-Token",
			WebhookToken:      webhookToken,
			ReferencePrefix:   "xnd",
			CheckoutBaseURL:   "https://mock-xendit.local",
			VirtualAccountTag: "XND",
		},
	}
}

var _ port.Provider = Provider{}
