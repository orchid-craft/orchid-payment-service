package v1

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/port"
	"github.com/orchid-craft/orchid-payment-service/modules/payment/usecase"

	"github.com/go-chi/chi/v5"
)

type paymentHandler struct {
	payments *usecase.PaymentUsecase
}

func NewPaymentHandler(payments *usecase.PaymentUsecase) *paymentHandler {
	return &paymentHandler{payments: payments}
}

func (h *paymentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var cmd usecase.CreatePaymentCommand
	body := http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	if err := json.NewDecoder(body).Decode(&cmd); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.payments.Create(r.Context(), cmd)
	if err != nil {
		if result != nil {
			writeJSON(w, http.StatusAccepted, result)
			return
		}
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *paymentHandler) Get(w http.ResponseWriter, r *http.Request) {
	result, err := h.payments.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			writeError(w, http.StatusNotFound, err)
		} else {
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *paymentHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	bodyReader := http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	body, err := io.ReadAll(bodyReader)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	provider := usecase.ProviderName(
		strings.ToLower(chi.URLParam(r, "provider")),
	)
	err = h.payments.HandleWebhook(
		r.Context(),
		provider,
		port.WebhookRequest{
			Headers: requestHeaders(r),
			Body:    body,
		},
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func requestHeaders(r *http.Request) map[string]string {
	headers := make(map[string]string, len(r.Header))
	for key, values := range r.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	return headers
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(headerContentType, contentTypeJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(
		w,
		status,
		map[string]string{
			errorResponseField: err.Error(),
		},
	)
}
