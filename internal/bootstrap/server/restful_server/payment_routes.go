package restfulServer

import (
	paymentApi "github.com/orchid-craft/orchid-payment-service/modules/payment/delivery/api/rest"

	"github.com/orchid-craft/orchid-payment-service/internal/bootstrap/container"

	"github.com/go-chi/chi/v5"
)

// SetupPaymentRoutes configures payment endpoints using dependencies from the container.
func SetupPaymentRoutes(app *chi.Mux, container *container.Container) {
	container.Log.Info("Initialize payment handler...")
	paymentApi.NewPaymentHandler(app, container)
}
