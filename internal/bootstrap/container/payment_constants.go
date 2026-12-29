package container

// Payment provider environment variable keys.
const (
	envXenditSecretKey          = "XENDIT_SECRET_KEY"
	envXenditCallbackToken      = "XENDIT_CALLBACK_TOKEN"
	envXenditMockWebhookToken   = "XENDIT_MOCK_WEBHOOK_TOKEN"
	envXenditBaseURL            = "XENDIT_BASE_URL"
	envXenditCountry            = "XENDIT_COUNTRY"
	envXenditEWalletChannel     = "XENDIT_EWALLET_CHANNEL"
	envMidtransMockWebhookToken = "MIDTRANS_MOCK_WEBHOOK_TOKEN"
	envDOKUMockWebhookToken     = "DOKU_MOCK_WEBHOOK_TOKEN"
	envMockWebhookToken         = "MOCK_WEBHOOK_TOKEN"
)

// Payment provider defaults.
const (
	defaultXenditCallbackToken  = "xendit-local-token"
	defaultXenditBaseURL        = "https://api.xendit.co"
	defaultXenditCountry        = "ID"
	defaultXenditEWalletChannel = "OVO,DANA,GOPAY,SHOPEEPAY,LINKAJA"
	defaultMidtransWebhookToken = "midtrans-local-token"
	defaultDOKUWebhookToken     = "doku-local-token"
	defaultMockWebhookToken     = "local-mock-token"
)
