package domain

type PaymentStatus string

// AttemptStatus is the status of a single provider payment attempt.
type AttemptStatus string

// IsTerminal reports whether the attempt status is final.
func (s AttemptStatus) IsTerminal() bool {
	switch s {
	case AttemptStatusSucceeded,
		AttemptStatusFailed,
		AttemptStatusExpired,
		AttemptStatusCancelled:
		return true
	default:
		return false
	}
}

// PaymentStatusForAttempt maps a terminal attempt status to a payment status.
func PaymentStatusForAttempt(status AttemptStatus) (PaymentStatus, bool) {
	switch status {
	case AttemptStatusSucceeded:
		return PaymentStatusSucceeded, true
	case AttemptStatusFailed:
		return PaymentStatusFailed, true
	case AttemptStatusExpired:
		return PaymentStatusExpired, true
	case AttemptStatusCancelled:
		return PaymentStatusCancelled, true
	default:
		return "", false
	}
}
