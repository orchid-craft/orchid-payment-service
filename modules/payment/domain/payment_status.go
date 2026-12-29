package domain

type PaymentStatus string

const (
	// PaymentStatusPending means the payment is waiting for completion.
	PaymentStatusPending PaymentStatus = "PENDING"
	// PaymentStatusSucceeded means the payment has been paid.
	PaymentStatusSucceeded PaymentStatus = "SUCCEEDED"
	// PaymentStatusFailed means the payment failed.
	PaymentStatusFailed PaymentStatus = "FAILED"
	// PaymentStatusExpired means the payment expired before payment.
	PaymentStatusExpired PaymentStatus = "EXPIRED"
	// PaymentStatusCancelled means the payment was cancelled.
	PaymentStatusCancelled PaymentStatus = "CANCELLED"
	// PaymentStatusRefunded means the payment has been refunded.
	PaymentStatusRefunded PaymentStatus = "REFUNDED"
)

// AttemptStatus is the status of a single provider payment attempt.
type AttemptStatus string

const (
	// AttemptStatusInitiated means the attempt was created locally.
	AttemptStatusInitiated AttemptStatus = "INITIATED"
	// AttemptStatusPending means the provider is awaiting payment.
	AttemptStatusPending AttemptStatus = "PENDING"
	// AttemptStatusUnknown means the provider outcome is uncertain.
	AttemptStatusUnknown AttemptStatus = "UNKNOWN"
	// AttemptStatusSucceeded means the provider confirmed payment.
	AttemptStatusSucceeded AttemptStatus = "SUCCEEDED"
	// AttemptStatusFailed means the provider rejected the payment.
	AttemptStatusFailed AttemptStatus = "FAILED"
	// AttemptStatusExpired means the attempt expired.
	AttemptStatusExpired AttemptStatus = "EXPIRED"
	// AttemptStatusCancelled means the attempt was cancelled.
	AttemptStatusCancelled AttemptStatus = "CANCELLED"
)
