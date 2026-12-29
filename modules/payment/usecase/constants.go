package usecase

import "time"

// Supported provider names.
const (
	ProviderXendit   ProviderName = "xendit"
	ProviderMidtrans ProviderName = "midtrans"
	ProviderDOKU     ProviderName = "doku"
	ProviderMock     ProviderName = "mock"
)

// Payment creation limits and defaults.
const (
	firstAttemptNumber    uint = 1
	generatedIDByteLength      = 16
	defaultPaymentExpiry       = 30 * time.Minute
)
