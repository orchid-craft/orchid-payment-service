package domain

type PaymentStatus string

// Payment lifecycle statuses.
const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusSucceeded PaymentStatus = "SUCCEEDED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusExpired   PaymentStatus = "EXPIRED"
	PaymentStatusCancelled PaymentStatus = "CANCELLED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
)

// AttemptStatus is the status of a single provider payment attempt.
type AttemptStatus string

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
