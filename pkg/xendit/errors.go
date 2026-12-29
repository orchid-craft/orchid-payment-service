package xendit

import (
	"errors"
	"fmt"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

// Xendit adapter errors.
var (
	errInvalidCreateRequest     = errors.New("invalid xendit create payment request")
	errInvalidMockCreateRequest = errors.New(
		"invalid xendit mock create payment request",
	)
	errEWalletChannelRequired = errors.New(
		"xendit e-wallet channel is required",
	)
	errMissingPaymentSessionID = errors.New(
		"xendit session response missing payment_session_id",
	)
	errProviderReferenceRequired = errors.New(
		"provider reference is required",
	)
	errReferenceNotOwned = errors.New(
		"provider reference does not belong to xendit",
	)
	errUnsupportedMethod = errors.New(
		"unsupported xendit payment method",
	)
	errUnsupportedWebhookStatus = errors.New(
		"unsupported webhook status",
	)
	errUnsupportedWebhookEvent = errors.New(
		"unsupported xendit webhook event",
	)
	errInvalidCallbackToken  = errors.New("invalid xendit callback token")
	errWebhookRequiredFields = errors.New(
		"event_id and provider_reference are required",
	)
	errWebhookProviderMismatch = errors.New(
		"webhook provider mismatch",
	)
	errWebhookReferenceMismatch = errors.New(
		"provider reference mismatch",
	)
	errWebhookMissingSessionID = errors.New(
		"xendit webhook is missing payment_session_id",
	)
	errFetchSessionForWebhook = errors.New(
		"fetch xendit session for webhook",
	)
	errDecodeWebhook  = errors.New("decode xendit webhook")
	errEncodeRequest  = errors.New("encode xendit request")
	errBuildRequest   = errors.New("build xendit request")
	errCallAPI        = errors.New("call xendit")
	errReadResponse   = errors.New("read xendit response")
	errResponseLarge  = errors.New("xendit response exceeds size limit")
	errDecodeResponse = errors.New(
		"decode xendit response",
	)
	errAPIStatus = errors.New("xendit api error")
)

func newUnsupportedMethodError(method domain.PaymentMethod) error {
	return fmt.Errorf("%w %q", errUnsupportedMethod, method)
}

func newUnsupportedWebhookStatusError(status string) error {
	return fmt.Errorf("%w %q", errUnsupportedWebhookStatus, status)
}

func newUnsupportedWebhookEventError(event string) error {
	return fmt.Errorf("%w %q", errUnsupportedWebhookEvent, event)
}

func newDecodeWebhookError(err error) error {
	return fmt.Errorf("%w: %w", errDecodeWebhook, err)
}

func newEncodeRequestError(err error) error {
	return fmt.Errorf("%w: %w", errEncodeRequest, err)
}

func newBuildRequestError(err error) error {
	return fmt.Errorf("%w: %w", errBuildRequest, err)
}

func newCallAPIError(err error) error {
	return fmt.Errorf("%w: %w", errCallAPI, err)
}

func newReadResponseError(err error) error {
	return fmt.Errorf("%w: %w", errReadResponse, err)
}

func newDecodeResponseError(err error) error {
	return fmt.Errorf("%w: %w", errDecodeResponse, err)
}

func newFetchSessionForWebhookError(err error) error {
	return fmt.Errorf("%w: %w", errFetchSessionForWebhook, err)
}

func newAPIError(statusCode int, code, message string) error {
	return fmt.Errorf(
		"%w (status %d, code %s): %s",
		errAPIStatus,
		statusCode,
		code,
		message,
	)
}

func newAPIStatusError(statusCode int, message string) error {
	return fmt.Errorf(
		"%w (status %d): %s",
		errAPIStatus,
		statusCode,
		message,
	)
}
