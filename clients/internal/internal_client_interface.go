package internalClient

import authService "github.com/orchid-craft/orchid-payment-service/clients/internal/auth-service"

type InternalClientService struct {
	// TODO : add others service
	AuthService authService.AuthServiceInterface
}
