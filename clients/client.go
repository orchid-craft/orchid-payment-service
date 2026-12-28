package clients

import (
	externalClient "github.com/orchid-craft/orchid-payment-service/clients/external"
	internalClient "github.com/orchid-craft/orchid-payment-service/clients/internal"
)

type Client struct {
	InternalClient *internalClient.InternalClientService
	ExternalClient *externalClient.ExternalClientService
}

func NewClient() *Client {
	return &Client{
		InternalClient: internalClient.ApplyInternalClient(),
		ExternalClient: externalClient.ApplyExternalClient(),
	}
}
