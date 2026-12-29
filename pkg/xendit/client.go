package xendit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

const (
	// sessionsPath is the Xendit Payment Session API path.
	sessionsPath = "/sessions"
	// maxResponseBytes limits how much of a Xendit response body is read.
	maxResponseBytes = 1 << 20
	// defaultHTTPTimeout is the timeout for Xendit HTTP requests.
	defaultHTTPTimeout = 15 * time.Second
)

const (
	// sessionTypePay creates a one-off payment session.
	sessionTypePay = "PAY"
	// sessionModePaymentLink delivers the Xendit-hosted checkout page.
	sessionModePaymentLink = "PAYMENT_LINK"
)

const (
	// channelQRIS is the Xendit channel code for QRIS payments.
	channelQRIS = "QRIS"
	// channelCards is the Xendit channel code for card payments.
	channelCards = "CARDS"
)

const (
	// channelBCAVirtual is the BCA virtual account channel.
	channelBCAVirtual = "BCA_VIRTUAL_ACCOUNT"
	// channelBNIVirtual is the BNI virtual account channel.
	channelBNIVirtual = "BNI_VIRTUAL_ACCOUNT"
	// channelBRIVirtual is the BRI virtual account channel.
	channelBRIVirtual = "BRI_VIRTUAL_ACCOUNT"
	// channelMandiriVirtual is the Mandiri virtual account channel.
	channelMandiriVirtual = "MANDIRI_VIRTUAL_ACCOUNT"
	// channelPermataVirtual is the Permata virtual account channel.
	channelPermataVirtual = "PERMATA_VIRTUAL_ACCOUNT"
	// channelCIMBVirtual is the CIMB virtual account channel.
	channelCIMBVirtual = "CIMB_VIRTUAL_ACCOUNT"
	// channelBSIVirtual is the BSI virtual account channel.
	channelBSIVirtual = "BSI_VIRTUAL_ACCOUNT"
	// channelBJBVirtual is the BJB virtual account channel.
	channelBJBVirtual = "BJB_VIRTUAL_ACCOUNT"
	// channelBNCVirtual is the BNC virtual account channel.
	channelBNCVirtual = "BNC_VIRTUAL_ACCOUNT"
	// channelBSSVirtual is the BSS virtual account channel.
	channelBSSVirtual = "BSS_VIRTUAL_ACCOUNT"
	// channelMuamalatVirtual is the Muamalat virtual account channel.
	channelMuamalatVirtual = "MUAMALAT_VIRTUAL_ACCOUNT"
	// channelHANAVirtual is the HANA virtual account channel.
	channelHANAVirtual = "HANA_VIRTUAL_ACCOUNT"
)

const (
	// channelOVO is the OVO e-wallet channel.
	channelOVO = "OVO"
	// channelDANA is the DANA e-wallet channel.
	channelDANA = "DANA"
	// channelGoPay is the GoPay e-wallet channel.
	channelGoPay = "GOPAY"
	// channelShopeePay is the ShopeePay e-wallet channel.
	channelShopeePay = "SHOPEEPAY"
	// channelLinkAja is the LinkAja e-wallet channel.
	channelLinkAja = "LINKAJA"
)

func defaultVAChannels() []string {
	return []string{
		channelBCAVirtual,
		channelBNIVirtual,
		channelBRIVirtual,
		channelMandiriVirtual,
		channelPermataVirtual,
		channelCIMBVirtual,
		channelBSIVirtual,
		channelBJBVirtual,
		channelBNCVirtual,
		channelBSSVirtual,
		channelMuamalatVirtual,
		channelHANAVirtual,
	}
}

func defaultEWalletChannels() []string {
	return []string{
		channelOVO,
		channelDANA,
		channelGoPay,
		channelShopeePay,
		channelLinkAja,
	}
}

type httpGateway struct {
	cfg    Config
	client *http.Client
}

func newHTTPGateway(cfg Config) *httpGateway {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{
			Timeout: defaultHTTPTimeout,
		}
	}
	return &httpGateway{
		cfg:    cfg,
		client: client,
	}
}

func (g *httpGateway) CreatePayment(
	ctx context.Context,
	req paymentRequest,
) (*paymentResponse, error) {
	if req.PaymentID == "" || req.AttemptID == "" || req.Amount <= 0 {
		return nil, fmt.Errorf("invalid xendit create payment request")
	}
	channels, err := g.channelsFor(req.Method)
	if err != nil {
		return nil, err
	}

	payload := g.sessionRequest(req, channels)
	var response sessionResponse
	if err := g.doJSON(
		ctx,
		http.MethodPost,
		sessionsPath,
		payload,
		&response,
	); err != nil {
		return nil, err
	}
	if response.PaymentSessionID == "" {
		return nil, fmt.Errorf("xendit session response missing payment_session_id")
	}

	return &paymentResponse{
		ID:         response.PaymentSessionID,
		Status:     response.Status,
		PaymentURL: response.PaymentLinkURL,
		ExpiresAt:  response.ExpiresAt,
		Amount:     response.Amount,
		Currency:   response.Currency,
		PaidAt:     paidAtForStatus(response.Status, response.Updated),
	}, nil
}

func (g *httpGateway) GetPayment(
	ctx context.Context,
	reference string,
) (*paymentResponse, error) {
	if reference == "" {
		return nil, fmt.Errorf("provider reference is required")
	}
	path := sessionsPath + "/" + url.PathEscape(reference)
	var response sessionResponse
	if err := g.doJSON(
		ctx,
		http.MethodGet,
		path,
		nil,
		&response,
	); err != nil {
		return nil, err
	}
	if response.PaymentSessionID == "" {
		response.PaymentSessionID = reference
	}

	return &paymentResponse{
		ID:         response.PaymentSessionID,
		Status:     response.Status,
		PaymentURL: response.PaymentLinkURL,
		ExpiresAt:  response.ExpiresAt,
		Amount:     response.Amount,
		Currency:   response.Currency,
		PaidAt:     paidAtForStatus(response.Status, response.Updated),
	}, nil
}

func (g *httpGateway) sessionRequest(
	req paymentRequest,
	channels []string,
) createSessionRequest {
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	country := strings.ToUpper(strings.TrimSpace(g.cfg.Country))
	if country == "" {
		country = "ID"
	}

	payload := createSessionRequest{
		ReferenceID:            req.AttemptID,
		SessionType:            sessionTypePay,
		Mode:                   sessionModePaymentLink,
		Amount:                 req.Amount,
		Currency:               currency,
		Country:                country,
		Customer:               buildSessionCustomer(req),
		AllowedPaymentChannels: channels,
		Description:            sessionDescription(req),
	}
	if !req.ExpiresAt.IsZero() {
		expires := req.ExpiresAt.UTC()
		payload.ExpiresAt = &expires
	}
	if req.CallbackURL != "" {
		payload.SuccessReturnURL = req.CallbackURL
		payload.CancelReturnURL = req.CallbackURL
	}

	metadata := map[string]string{}
	if req.PaymentID != "" {
		metadata["payment_id"] = req.PaymentID
	}
	if req.AttemptID != "" {
		metadata["attempt_id"] = req.AttemptID
	}
	if req.InvoiceNumber != "" {
		metadata["invoice_number"] = req.InvoiceNumber
	}
	if len(metadata) > 0 {
		payload.Metadata = metadata
	}
	return payload
}

func (g *httpGateway) channelsFor(
	method domain.PaymentMethod,
) ([]string, error) {
	if override := g.cfg.AllowedChannels[method]; len(override) > 0 {
		return normalizeChannels(override), nil
	}

	switch method {
	case domain.PaymentMethodQRIS:
		return []string{channelQRIS}, nil
	case domain.PaymentMethodVA:
		return defaultVAChannels(), nil
	case domain.PaymentMethodCC, domain.PaymentMethodKKI:
		return []string{channelCards}, nil
	case domain.PaymentMethodBPD:
		// Xendit has no generic BPD channel; use its VA channel set as fallback.
		return defaultVAChannels(), nil
	case domain.PaymentMethodEWallet:
		if strings.TrimSpace(g.cfg.EWalletChannel) == "" {
			return defaultEWalletChannels(), nil
		}
		channels := normalizeChannels(strings.Split(g.cfg.EWalletChannel, ","))
		if len(channels) == 0 {
			return defaultEWalletChannels(), nil
		}
		return channels, nil
	default:
		return nil, fmt.Errorf(
			"unsupported xendit payment method %q",
			method,
		)
	}
}

func normalizeChannels(channels []string) []string {
	result := make([]string, 0, len(channels))
	seen := map[string]bool{}
	for _, channel := range channels {
		channel = strings.ToUpper(strings.TrimSpace(channel))
		if channel == "" || seen[channel] {
			continue
		}
		seen[channel] = true
		result = append(result, channel)
	}
	return result
}

func buildSessionCustomer(req paymentRequest) *sessionCustomer {
	name := strings.TrimSpace(req.Customer.Name)
	email := strings.TrimSpace(req.Customer.Email)
	phone := normalizePhone(req.Customer.Phone)
	if name == "" && email == "" && phone == "" {
		return nil
	}

	givenNames, surname := splitName(name)
	givenNames = alphanumeric(givenNames)
	if givenNames == "" {
		givenNames = "Customer"
	}
	surname = alphanumeric(surname)

	reference := alphanumeric(req.PaymentID)
	if reference == "" {
		reference = "customer"
	}
	return &sessionCustomer{
		Type:         "INDIVIDUAL",
		ReferenceID:  reference,
		Email:        email,
		MobileNumber: phone,
		IndividualDetail: sessionIndividualDetail{
			GivenNames: givenNames,
			Surname:    surname,
		},
	}
}

func splitName(name string) (string, string) {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

func alphanumeric(value string) string {
	return strings.Map(
		func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return r
			}
			return -1
		},
		value,
	)
}

func normalizePhone(phone string) string {
	value := strings.TrimSpace(phone)
	if value == "" {
		return ""
	}
	value = strings.NewReplacer(
		" ",
		"",
		"-",
		"",
		"(",
		"",
		")",
		"",
	).Replace(value)
	switch {
	case strings.HasPrefix(value, "+"):
		return value
	case strings.HasPrefix(value, "0"):
		return "+62" + strings.TrimPrefix(value, "0")
	case strings.HasPrefix(value, "62"):
		return "+" + value
	default:
		return value
	}
}

func sessionDescription(req paymentRequest) string {
	if req.InvoiceNumber != "" {
		return "Payment " + req.InvoiceNumber
	}
	return "Payment " + req.PaymentID
}

func (g *httpGateway) doJSON(
	ctx context.Context,
	method string,
	path string,
	payload any,
	out any,
) error {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode xendit request: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	endpoint := strings.TrimRight(g.cfg.BaseURL, "/") + path
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return fmt.Errorf("build xendit request: %w", err)
	}
	request.SetBasicAuth(g.cfg.SecretKey, "")
	request.Header.Set("Accept", "application/json")
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := g.client.Do(request)
	if err != nil {
		return fmt.Errorf("call xendit: %w", err)
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(
		io.LimitReader(response.Body, maxResponseBytes+1),
	)
	if err != nil {
		return fmt.Errorf("read xendit response: %w", err)
	}
	if len(raw) > maxResponseBytes {
		return fmt.Errorf("xendit response exceeds size limit")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return xenditAPIError(response.StatusCode, raw)
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode xendit response: %w", err)
	}
	return nil
}

func xenditAPIError(statusCode int, body []byte) error {
	var apiErr apiErrorResponse
	if err := json.Unmarshal(body, &apiErr); err == nil &&
		(apiErr.Message != "" || apiErr.ErrorCode != "") {
		return fmt.Errorf(
			"xendit api error (status %d, code %s): %s",
			statusCode,
			apiErr.ErrorCode,
			apiErr.Message,
		)
	}
	message := strings.TrimSpace(string(body))
	if len(message) > 300 {
		message = message[:300]
	}
	return fmt.Errorf(
		"xendit api error (status %d): %s",
		statusCode,
		message,
	)
}

func paidAtForStatus(status string, updated time.Time) *time.Time {
	if !isSuccessStatus(status) || updated.IsZero() {
		return nil
	}
	paidAt := updated
	return &paidAt
}

func isSuccessStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "COMPLETED", "SUCCEEDED", "PAID":
		return true
	default:
		return false
	}
}
