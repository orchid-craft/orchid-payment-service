package xendit

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

type mockGateway struct{}

func newMockGateway() *mockGateway {
	return &mockGateway{}
}

func (g *mockGateway) CreatePayment(
	_ context.Context,
	req paymentRequest,
) (*paymentResponse, error) {
	if req.PaymentID == "" || req.AttemptID == "" || req.Amount <= 0 {
		return nil, errInvalidMockCreateRequest
	}
	if req.Method == domain.PaymentMethodEWallet && req.EWalletChannel == "" {
		return nil, errEWalletChannelRequired
	}

	response := newMockPaymentResponse(req)
	if err := applyMockInstructions(response, req); err != nil {
		return nil, err
	}
	return response, nil
}

func newMockPaymentResponse(req paymentRequest) *paymentResponse {
	expiry := req.ExpiresAt
	return &paymentResponse{
		ID:        mockProviderReference(req.AttemptID),
		Status:    statusPending,
		ExpiresAt: &expiry,
	}
}

func applyMockInstructions(
	response *paymentResponse,
	req paymentRequest,
) error {
	switch req.Method {
	case domain.PaymentMethodQRIS:
		response.PaymentURL =
			mockCheckoutBaseURL + mockCheckoutPath + req.AttemptID
		response.QRCode = formatMockQRCode(response.ID, req.Amount)
	case domain.PaymentMethodVA, domain.PaymentMethodBPD:
		response.AccountNumber = mockVirtualAccountNumber(req.AttemptID)
		response.PaymentURL =
			mockCheckoutBaseURL + mockVirtualAccountPath + req.AttemptID
	case domain.PaymentMethodCC, domain.PaymentMethodKKI:
		response.PaymentURL = mockCheckoutBaseURL + mockCardPath + req.AttemptID
	case domain.PaymentMethodEWallet:
		response.PaymentURL =
			mockCheckoutBaseURL + mockEWalletPath + req.AttemptID
	default:
		return newUnsupportedMethodError(req.Method)
	}
	return nil
}

func formatMockQRCode(reference string, amount int64) string {
	return fmt.Sprintf(mockQRCodeFormat, reference, amount)
}

func mockProviderReference(attemptID string) string {
	return referencePrefix + referenceSeparator + strings.ToUpper(attemptID)
}

func hasMockReferencePrefix(reference string) bool {
	prefix := referencePrefix + referenceSeparator
	return strings.HasPrefix(strings.ToLower(reference), prefix)
}

func mockVirtualAccountNumber(attemptID string) string {
	sum := sha256.Sum256([]byte(mockHashPrefix + attemptID))
	accountHash := binary.BigEndian.Uint32(sum[:mockHashBytes])
	return fmt.Sprintf(accountNumberFormat, virtualAccountTag, accountHash)
}

func (g *mockGateway) GetPayment(
	_ context.Context,
	reference string,
) (*paymentResponse, error) {
	if reference == "" {
		return nil, errProviderReferenceRequired
	}
	if !hasMockReferencePrefix(reference) {
		return nil, errReferenceNotOwned
	}

	return &paymentResponse{
		ID:     reference,
		Status: statusPending,
	}, nil
}
