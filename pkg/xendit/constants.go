package xendit

import "time"

// Provider identity.
const (
	providerName = "xendit"
)

// Default adapter configuration.
const (
	defaultCallbackToken     = "local-mock-token"
	defaultBaseURL           = "https://api.xendit.co"
	defaultCountry           = "ID"
	defaultMockEWallet       = channelOVO
	defaultCustomerName      = "Customer"
	defaultCustomerReference = "customer"
)

// Callback token headers.
const (
	headerCallbackToken     = "x-callback-token"
	headerMockCallbackToken = "X-Xendit-Callback-Token"
)

// HTTP client and request configuration.
const (
	sessionsPath             = "/sessions"
	maxResponseBytes         = 1 << 20
	maxErrorBodyLength       = 300
	defaultHTTPTimeout       = 15 * time.Second
	headerAccept             = "Accept"
	headerContentType        = "Content-Type"
	contentTypeJSON          = "application/json"
	channelListSeparator     = ","
	sessionDescriptionPrefix = "Payment "
	webhookEventIDSeparator  = ":"
)

// Phone number normalization configuration.
const (
	indonesiaInternationalCode = "+62"
	indonesiaCountryCode       = "62"
	indonesiaLocalPrefix       = "0"
	internationalPhoneMarker   = "+"
)

// Xendit Payment Session configuration.
const (
	sessionTypePay         = "PAY"
	sessionModePaymentLink = "PAYMENT_LINK"
)

// Session metadata keys.
const (
	metadataPaymentID     = "payment_id"
	metadataAttemptID     = "attempt_id"
	metadataInvoiceNumber = "invoice_number"
)

// Customer configuration.
const (
	customerTypeIndividual = "INDIVIDUAL"
)

// Xendit status values.
const (
	statusActive         = "ACTIVE"
	statusPending        = "PENDING"
	statusRequiresAction = "REQUIRES_ACTION"
	statusCompleted      = "COMPLETED"
	statusSucceeded      = "SUCCEEDED"
	statusPaid           = "PAID"
	statusFailed         = "FAILED"
	statusExpired        = "EXPIRED"
	statusCanceled       = "CANCELED"
	statusCancelled      = "CANCELLED"
)

// Xendit webhook events.
const (
	eventPaymentSessionCompleted = "payment_session.completed"
	eventPaymentSessionExpired   = "payment_session.expired"
	eventPaymentSessionCanceled  = "payment_session.canceled"
	eventPaymentSessionCancelled = "payment_session.cancelled"
)

// Direct payment channel codes.
const (
	channelQRIS  = "QRIS"
	channelCards = "CARDS"
)

// Virtual account channel codes.
const (
	channelBCAVirtual      = "BCA_VIRTUAL_ACCOUNT"
	channelBNIVirtual      = "BNI_VIRTUAL_ACCOUNT"
	channelBRIVirtual      = "BRI_VIRTUAL_ACCOUNT"
	channelMandiriVirtual  = "MANDIRI_VIRTUAL_ACCOUNT"
	channelPermataVirtual  = "PERMATA_VIRTUAL_ACCOUNT"
	channelCIMBVirtual     = "CIMB_VIRTUAL_ACCOUNT"
	channelBSIVirtual      = "BSI_VIRTUAL_ACCOUNT"
	channelBJBVirtual      = "BJB_VIRTUAL_ACCOUNT"
	channelBNCVirtual      = "BNC_VIRTUAL_ACCOUNT"
	channelBSSVirtual      = "BSS_VIRTUAL_ACCOUNT"
	channelMuamalatVirtual = "MUAMALAT_VIRTUAL_ACCOUNT"
	channelHANAVirtual     = "HANA_VIRTUAL_ACCOUNT"
)

// E-wallet channel codes.
const (
	channelOVO       = "OVO"
	channelDANA      = "DANA"
	channelGoPay     = "GOPAY"
	channelShopeePay = "SHOPEEPAY"
	channelLinkAja   = "LINKAJA"
)

// Mock gateway reference and payment URL configuration.
const (
	referencePrefix        = "xnd"
	referenceSeparator     = "-"
	mockCheckoutBaseURL    = "https://mock-xendit.local"
	mockCheckoutPath       = "/checkout/"
	mockVirtualAccountPath = "/va/"
	mockCardPath           = "/card/"
	mockEWalletPath        = "/ewallet/"
	virtualAccountTag      = "XND"
	mockHashPrefix         = "xendit:"
	mockHashBytes          = 4
	accountNumberFormat    = "%s%010d"
	mockQRCodeFormat       = "MOCKQR|xendit|%s|%d"
)
