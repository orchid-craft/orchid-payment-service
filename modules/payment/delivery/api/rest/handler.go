package api

import (
	"github.com/orchid-craft/orchid-payment-service/internal/bootstrap/container"
	v1 "github.com/orchid-craft/orchid-payment-service/modules/payment/delivery/api/rest/v1"

	"github.com/go-chi/chi/v5"
)

// NewPaymentHandler configures payment routes with dependencies from the application container.
func NewPaymentHandler(app chi.Router, c *container.Container) {
	paymentHandler := v1.NewPaymentHandler(c.GetDI().GetPayment().Usecase)

	app.Post("/payments", paymentHandler.Create)
	app.Get("/payments/{id}", paymentHandler.Get)
	app.Post("/webhooks/{provider}", paymentHandler.Webhook)
}
