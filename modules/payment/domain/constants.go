package domain

// Supported payment method codes.
const (
	PaymentMethodQRIS    PaymentMethod = "QRIS"
	PaymentMethodVA      PaymentMethod = "VA"
	PaymentMethodCC      PaymentMethod = "CC"
	PaymentMethodKKI     PaymentMethod = "KKI"
	PaymentMethodBPD     PaymentMethod = "BPD"
	PaymentMethodEWallet PaymentMethod = "EWALLET"
)

// Payment lifecycle statuses.
const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusSucceeded PaymentStatus = "SUCCEEDED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusExpired   PaymentStatus = "EXPIRED"
	PaymentStatusCancelled PaymentStatus = "CANCELLED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
)

// Payment attempt lifecycle statuses.
const (
	AttemptStatusInitiated AttemptStatus = "INITIATED"
	AttemptStatusPending   AttemptStatus = "PENDING"
	AttemptStatusUnknown   AttemptStatus = "UNKNOWN"
	AttemptStatusSucceeded AttemptStatus = "SUCCEEDED"
	AttemptStatusFailed    AttemptStatus = "FAILED"
	AttemptStatusExpired   AttemptStatus = "EXPIRED"
	AttemptStatusCancelled AttemptStatus = "CANCELLED"
)
