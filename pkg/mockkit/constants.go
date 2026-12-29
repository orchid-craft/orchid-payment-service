package mockkit

// Default mock provider configuration.
const (
	defaultWebhookHeader         = "X-Mock-Token"
	defaultWebhookToken          = "local-mock-token"
	defaultCheckoutBaseURLPrefix = "https://mock-payment.local/"
)

// Mock payment simulation configuration.
const (
	referenceSeparator  = "-"
	checkoutPath        = "/checkout/"
	virtualAccountPath  = "/va/"
	cardPath            = "/card/"
	ewalletPath         = "/ewallet/"
	qrCodeFormat        = "MOCKQR|%s|%s|%d"
	accountNumberFormat = "%s%010d"
	accountHashInputSep = ":"
	accountHashBytes    = 4
)
