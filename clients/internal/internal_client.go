package internalClient

import (
	authService "github.com/orchid-craft/orchid-payment-service/clients/internal/auth-service"
)

func ApplyInternalClient() *InternalClientService {
	return &InternalClientService{
		// TODO : add others service
		AuthService: authService.NewAuthService(),
	}
}
