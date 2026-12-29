package xendit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/orchid-craft/orchid-payment-service/modules/payment/domain"
)

var phoneNumberReplacer = strings.NewReplacer(
	" ",
	"",
	"-",
	"",
	"(",
	"",
	")",
	"",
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
		return nil, errInvalidCreateRequest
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
		return nil, errMissingPaymentSessionID
	}

	return newSessionPaymentResponse(response, ""), nil
}

func (g *httpGateway) GetPayment(
	ctx context.Context,
	reference string,
) (*paymentResponse, error) {
	if reference == "" {
		return nil, errProviderReferenceRequired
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

	return newSessionPaymentResponse(response, reference), nil
}

func newSessionPaymentResponse(
	response sessionResponse,
	fallbackID string,
) *paymentResponse {
	id := response.PaymentSessionID
	if id == "" {
		id = fallbackID
	}
	return &paymentResponse{
		ID:         id,
		Status:     response.Status,
		PaymentURL: response.PaymentLinkURL,
		ExpiresAt:  response.ExpiresAt,
		Amount:     response.Amount,
		Currency:   response.Currency,
		PaidAt:     paidAtForSessionStatus(response.Status, response.Updated),
	}
}

func paidAtForSessionStatus(
	status string,
	updated time.Time,
) *time.Time {
	if normalizeAttemptStatus(status) != domain.AttemptStatusSucceeded ||
		updated.IsZero() {
		return nil
	}
	paidAt := updated
	return &paidAt
}

func (g *httpGateway) sessionRequest(
	req paymentRequest,
	channels []string,
) createSessionRequest {
	payload := createSessionRequest{
		ReferenceID:            req.AttemptID,
		SessionType:            sessionTypePay,
		Mode:                   sessionModePaymentLink,
		Amount:                 req.Amount,
		Currency:               strings.ToUpper(strings.TrimSpace(req.Currency)),
		Country:                sessionCountry(g.cfg.Country),
		Customer:               buildSessionCustomer(req),
		AllowedPaymentChannels: channels,
		Description:            sessionDescription(req),
		Metadata:               sessionMetadata(req),
	}
	if !req.ExpiresAt.IsZero() {
		expires := req.ExpiresAt.UTC()
		payload.ExpiresAt = &expires
	}
	if req.CallbackURL != "" {
		payload.SuccessReturnURL = req.CallbackURL
		payload.CancelReturnURL = req.CallbackURL
	}
	return payload
}

func sessionCountry(country string) string {
	value := strings.ToUpper(strings.TrimSpace(country))
	if value == "" {
		return defaultCountry
	}
	return value
}

func sessionMetadata(req paymentRequest) map[string]string {
	metadata := make(map[string]string, 3)
	addMetadata(metadata, metadataPaymentID, req.PaymentID)
	addMetadata(metadata, metadataAttemptID, req.AttemptID)
	addMetadata(metadata, metadataInvoiceNumber, req.InvoiceNumber)
	if len(metadata) == 0 {
		return nil
	}
	return metadata
}

func addMetadata(metadata map[string]string, key, value string) {
	if value != "" {
		metadata[key] = value
	}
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
	case domain.PaymentMethodVA, domain.PaymentMethodBPD:
		// Xendit has no generic BPD channel; use its VA channel set.
		return defaultVAChannels(), nil
	case domain.PaymentMethodCC, domain.PaymentMethodKKI:
		return []string{channelCards}, nil
	case domain.PaymentMethodEWallet:
		return g.eWalletChannels(), nil
	default:
		return nil, newUnsupportedMethodError(method)
	}
}

func (g *httpGateway) eWalletChannels() []string {
	if strings.TrimSpace(g.cfg.EWalletChannel) == "" {
		return defaultEWalletChannels()
	}

	channels := normalizeChannels(
		strings.Split(g.cfg.EWalletChannel, channelListSeparator),
	)
	if len(channels) == 0 {
		return defaultEWalletChannels()
	}
	return channels
}

func normalizeChannels(channels []string) []string {
	result := make([]string, 0, len(channels))
	seen := make(map[string]struct{}, len(channels))
	for _, channel := range channels {
		normalized := strings.ToUpper(strings.TrimSpace(channel))
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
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
		givenNames = defaultCustomerName
	}

	reference := alphanumeric(req.PaymentID)
	if reference == "" {
		reference = defaultCustomerReference
	}
	return &sessionCustomer{
		Type:         customerTypeIndividual,
		ReferenceID:  reference,
		Email:        email,
		MobileNumber: phone,
		IndividualDetail: sessionIndividualDetail{
			GivenNames: givenNames,
			Surname:    alphanumeric(surname),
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
	value = phoneNumberReplacer.Replace(value)
	switch {
	case strings.HasPrefix(value, internationalPhoneMarker):
		return value
	case strings.HasPrefix(value, indonesiaLocalPrefix):
		return indonesiaInternationalCode +
			strings.TrimPrefix(value, indonesiaLocalPrefix)
	case strings.HasPrefix(value, indonesiaCountryCode):
		return internationalPhoneMarker + value
	default:
		return value
	}
}

func sessionDescription(req paymentRequest) string {
	if req.InvoiceNumber != "" {
		return sessionDescriptionPrefix + req.InvoiceNumber
	}
	return sessionDescriptionPrefix + req.PaymentID
}

func (g *httpGateway) doJSON(
	ctx context.Context,
	method string,
	path string,
	payload any,
	out any,
) error {
	body, err := encodeJSONRequestBody(payload)
	if err != nil {
		return err
	}

	endpoint := strings.TrimRight(g.cfg.BaseURL, "/") + path
	request, err := g.newJSONRequest(ctx, method, endpoint, body)
	if err != nil {
		return err
	}

	response, err := g.client.Do(request)
	if err != nil {
		return newCallAPIError(err)
	}
	defer response.Body.Close()

	raw, err := readLimitedBody(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return xenditAPIError(response.StatusCode, raw)
	}
	return decodeJSONResponse(raw, out)
}

func encodeJSONRequestBody(payload any) (io.Reader, error) {
	if payload == nil {
		return nil, nil
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, newEncodeRequestError(err)
	}
	return bytes.NewReader(encoded), nil
}

func (g *httpGateway) newJSONRequest(
	ctx context.Context,
	method string,
	endpoint string,
	body io.Reader,
) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, newBuildRequestError(err)
	}

	request.SetBasicAuth(g.cfg.SecretKey, "")
	request.Header.Set(headerAccept, contentTypeJSON)
	if body != nil {
		request.Header.Set(headerContentType, contentTypeJSON)
	}
	return request, nil
}

func readLimitedBody(body io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(
		io.LimitReader(body, maxResponseBytes+1),
	)
	if err != nil {
		return nil, newReadResponseError(err)
	}
	if len(raw) > maxResponseBytes {
		return nil, errResponseLarge
	}
	return raw, nil
}

func decodeJSONResponse(raw []byte, out any) error {
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return newDecodeResponseError(err)
	}
	return nil
}

func xenditAPIError(statusCode int, body []byte) error {
	var apiErr apiErrorResponse
	if err := json.Unmarshal(body, &apiErr); err == nil &&
		(apiErr.Message != "" || apiErr.ErrorCode != "") {
		return newAPIError(statusCode, apiErr.ErrorCode, apiErr.Message)
	}

	message := strings.TrimSpace(string(body))
	if len(message) > maxErrorBodyLength {
		message = message[:maxErrorBodyLength]
	}
	return newAPIStatusError(statusCode, message)
}

func normalizeAttemptStatus(status string) domain.AttemptStatus {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case statusActive, statusPending, statusRequiresAction:
		return domain.AttemptStatusPending
	case statusCompleted, statusSucceeded, statusPaid:
		return domain.AttemptStatusSucceeded
	case statusFailed:
		return domain.AttemptStatusFailed
	case statusExpired:
		return domain.AttemptStatusExpired
	case statusCanceled, statusCancelled:
		return domain.AttemptStatusCancelled
	default:
		return domain.AttemptStatusUnknown
	}
}
