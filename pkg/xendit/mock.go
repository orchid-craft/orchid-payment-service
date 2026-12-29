package xendit

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

const (
	// referencePrefix prefixes provider references produced by the mock.
	referencePrefix = "xnd"
	// mockCheckoutBaseURL is the base URL for mock checkout links.
	mockCheckoutBaseURL = "https://mock-xendit.local"
	// virtualAccountTag prefixes generated mock virtual account numbers.
	virtualAccountTag = "XND"
)

type mockGateway struct {
	cfg Config
}

func newMockGateway(cfg Config) *mockGateway {
	return &mockGateway{cfg: cfg}
}

func (g *mockGateway) CreatePayment(
	_ context.Context,
	req paymentRequest,
) (*paymentResponse, error) {
	if req.PaymentID == "" || req.AttemptID == "" || req.Amount <= 0 {
		return nil, fmt.Errorf("invalid xendit mock create payment request")
	}
	if req.Method == domain.PaymentMethodEWallet && req.EWalletChannel == "" {
		return nil, fmt.Errorf("xendit e-wallet channel is required")
	}

	expiry := req.ExpiresAt
	ref := referencePrefix + "-" + strings.ToUpper(req.AttemptID)
	response := &paymentResponse{
		ID:        ref,
		Status:    "PENDING",
		ExpiresAt: &expiry,
	}

	switch req.Method {
	case domain.PaymentMethodQRIS:
		response.PaymentURL = mockCheckoutBaseURL + "/checkout/" + req.AttemptID
		response.QRCode = "MOCKQR|xendit|" + ref + "|" + fmt.Sprint(req.Amount)
	case domain.PaymentMethodVA, domain.PaymentMethodBPD:
		sum := sha256.Sum256([]byte("xendit:" + req.AttemptID))
		accountHash := int64(sum[0])<<32 |
			int64(sum[1])<<24 |
			int64(sum[2])<<16 |
			int64(sum[3])<<8 |
			int64(sum[4])
		response.AccountNumber = fmt.Sprintf(
			"%s%010d",
			virtualAccountTag,
			accountHash,
		)
		response.PaymentURL = mockCheckoutBaseURL + "/va/" + req.AttemptID
	case domain.PaymentMethodCC, domain.PaymentMethodKKI:
		response.PaymentURL = mockCheckoutBaseURL + "/card/" + req.AttemptID
	case domain.PaymentMethodEWallet:
		response.PaymentURL = mockCheckoutBaseURL + "/ewallet/" + req.AttemptID
	default:
		return nil, fmt.Errorf("unsupported payment method %q", req.Method)
	}

	return response, nil
}

func (g *mockGateway) GetPayment(
	_ context.Context,
	chargeID string,
) (*paymentResponse, error) {
	if chargeID == "" {
		return nil, fmt.Errorf("provider reference is required")
	}
	if !strings.HasPrefix(strings.ToLower(chargeID), referencePrefix+"-") {
		return nil, fmt.Errorf("provider reference does not belong to xendit")
	}

	return &paymentResponse{
		ID:     chargeID,
		Status: "PENDING",
	}, nil
}
