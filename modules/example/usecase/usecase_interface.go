package usecase

import (
	"context"
	modelUsecase "github.com/orchid-craft/orchid-payment-service/modules/example/usecase/models"
)

type ExampleUsecaseInterface interface {
	GetWelcome(ctx context.Context) modelUsecase.GetWelcome
}
