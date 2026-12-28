package domain

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusSucceeded PaymentStatus = "SUCCEEDED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusExpired   PaymentStatus = "EXPIRED"
	PaymentStatusCancelled PaymentStatus = "CANCELLED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
)

type AttemptStatus string

const (
	AttemptStatusInitiated AttemptStatus = "INITIATED"
	AttemptStatusPending   AttemptStatus = "PENDING"
	AttemptStatusUnknown   AttemptStatus = "UNKNOWN"
	AttemptStatusSucceeded AttemptStatus = "SUCCEEDED"
	AttemptStatusFailed    AttemptStatus = "FAILED"
	AttemptStatusExpired   AttemptStatus = "EXPIRED"
	AttemptStatusCancelled AttemptStatus = "CANCELLED"
)
