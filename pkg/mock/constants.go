package mock

// Provider defaults.
const (
	defaultProviderName = "mock"
	defaultWebhookToken = "local-mock-token"
)

// Mock response configuration.
const (
	webhookTokenHeader  = "X-Mock-Token"
	referenceSeparator  = "-"
	paymentURLBase      = "https://mock-payment.local/pay/"
	qrCodePrefix        = "MOCKQR:"
	accountNumberPrefix = "MOCK-"
)
