package restfulServer

import (
	"github.com/orchid-craft/orchid-payment-service/internal/bootstrap/container"
	api "github.com/orchid-craft/orchid-payment-service/modules/example/delivery/api/rest"

	"github.com/go-chi/chi/v5"
)

// SetupExampleRoutes configures the example routes with proper dependency injection
func SetupExampleRoutes(app *chi.Mux, container *container.Container) {
	container.Log.Info("Initialize example handler...")

	// Get DI from container instead of creating new instance
	di := container.GetDI()

	app.Group(func(exampleParty chi.Router) {
		api.NewExampleHandler(exampleParty, di)
	})
}
