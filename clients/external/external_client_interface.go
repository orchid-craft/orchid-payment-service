package externalClient

import (
	emailService "github.com/orchid-craft/orchid-payment-service/clients/external/email-service"
)

type ExternalClientService struct {
	// TODO : add others service
	EmailService emailService.EmailServiceInterface
}

func ApplyExternalClient() *ExternalClientService {
	return &ExternalClientService{
		EmailService: emailService.GetEmailService(),
	}
}
