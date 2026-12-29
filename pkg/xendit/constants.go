package xendit

import "time"

// Provider identity.
const (
	providerName = "xendit"
)

// Default adapter configuration.
const (
	defaultCallbackToken = "local-mock-token"
	defaultBaseURL       = "https://api.xendit.co"
	defaultCountry       = "ID"
	defaultMockEWallet   = channelOVO
)

// Callback token headers.
const (
	callbackTokenHeader = "X-Xendit-Callback-Token"
	realCallbackHeader  = "x-callback-token"
)

// HTTP client and request configuration.
const (
	sessionsPath       = "/sessions"
	maxResponseBytes   = 1 << 20
	defaultHTTPTimeout = 15 * time.Second
)

// Xendit Payment Session configuration.
const (
	sessionTypePay         = "PAY"
	sessionModePaymentLink = "PAYMENT_LINK"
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
	referencePrefix     = "xnd"
	mockCheckoutBaseURL = "https://mock-xendit.local"
	virtualAccountTag   = "XND"
)
