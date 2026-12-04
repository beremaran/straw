package control

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/http/httpguts"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

const (
	urlSchemeHTTP               = "http"
	urlSchemeHTTPS              = "https"
	maxFingerprintEvidenceBytes = 64
)

// BodyMode selects how a request or response body is transported.
type BodyMode string

// Body mode values accepted by the REST request API.
const (
	BodyModeInlineBase64 BodyMode = "inline_base64"
	BodyModeReceipt      BodyMode = "receipt"
)

var errInvalidBodyMode = errors.New("invalid body mode")

func parseBodyMode(value string) (BodyMode, error) {
	mode := BodyMode(value)
	switch mode {
	case BodyModeInlineBase64, BodyModeReceipt:
		return mode, nil
	default:
		return "", fmt.Errorf("%w: %q", errInvalidBodyMode, value)
	}
}

func projectFingerprintEvidence(value string) string {
	if len(value) > maxFingerprintEvidenceBytes {
		return ""
	}

	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}

		return ""
	}

	return value
}

// Ingress types used in routing and telemetry. Derived from the protocol's IngressMode enum through the shared
// egress projection, so the REST vocabulary has a single source.
var (
	IngressTypeREST      = sdkegress.IngressModeREST[strawpb.IngressMode_INGRESS_MODE_REST]
	IngressTypeHTTPProxy = sdkegress.IngressModeREST[strawpb.IngressMode_INGRESS_MODE_HTTP_PROXY]
	IngressTypeConnect   = sdkegress.IngressModeREST[strawpb.IngressMode_INGRESS_MODE_CONNECT]
)

const (
	headerNameConnection         = "connection"
	headerCanonicalHost          = "Host"
	headerCanonicalContentType   = "Content-Type"
	headerCanonicalContentLength = "Content-Length"
	requestBodyExceedsLimit      = "request body exceeds limit"
	errorDetailDirectionRequest  = "request"
)

const (
	maxRequestHeaderCount     = 64
	maxRequestHeaderNameBytes = 64
	maxRequestHeaderBytes     = 16384
	minRequestTimeoutMs       = 1000
)

// RequestEnvelope is the JSON shape for POST /api/v1/requests.
type RequestEnvelope struct {
	Method           string                  `json:"method"`
	URL              string                  `json:"url"`
	Headers          []HeaderPair            `json:"headers,omitempty"`
	Body             *RequestBody            `json:"body,omitempty"`
	Routing          *RoutingHints           `json:"routing,omitempty"`
	Fingerprint      fingerprintProfileInput `json:"fingerprint_profile,omitzero"`
	TimeoutMs        uint64                  `json:"timeout_ms,omitempty"`
	Replayable       bool                    `json:"replayable"`
	ResponseBodyMode BodyMode                `json:"response_body_mode,omitempty"`
}

type fingerprintProfileInput struct {
	value string
	seen  bool
	err   *ValidationError
}

func (profile *fingerprintProfileInput) UnmarshalJSON(data []byte) error {
	if profile.seen {
		if profile.err == nil {
			profile.err = &ValidationError{Code: InvalidRequest, Message: "fingerprint_profile must not be repeated"}
		}

		return nil
	}

	profile.seen = true
	if len(data) == 0 || data[0] != '"' {
		profile.err = &ValidationError{Code: InvalidRequest, Message: "fingerprint_profile must be a string"}

		return nil
	}

	err := json.Unmarshal(data, &profile.value)
	if err != nil {
		return fmt.Errorf("decode fingerprint_profile: %w", err)
	}

	return nil
}

func (profile fingerprintProfileInput) IsZero() bool {
	return profile.value == ""
}

func (profile fingerprintProfileInput) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(profile.value)
	if err != nil {
		return nil, fmt.Errorf("encode fingerprint_profile: %w", err)
	}

	return data, nil
}

// HeaderPair preserves header order and duplicates.
type HeaderPair struct {
	Name  string `json:"name"`
	Value string `json:"value_base64"`
}

// RequestBody carries an inline body or a previously verified receipt.
type RequestBody struct {
	Mode       BodyMode `json:"mode"`
	DataBase64 string   `json:"data_base64,omitempty"`
	ReceiptID  string   `json:"receipt_id,omitempty"`
}

// RoutingHints is the public per-request routing constraint object and the
// internal routing input used by the static deployment.
type RoutingHints struct {
	Tags            []string `json:"tags,omitempty"`
	Country         string   `json:"country,omitempty"`
	Region          string   `json:"region,omitempty"`
	IPType          string   `json:"ip_type,omitempty"`
	StickySessionID string   `json:"sticky_session_id,omitempty"`
}

// ValidatedRequest is the internal representation after validation.
type ValidatedRequest struct {
	Method           string
	URL              *url.URL
	Headers          []HeaderPair
	BodyData         []byte
	BodyReader       io.ReadCloser
	BodySizeBytes    int64
	BodyReceiptID    string
	BodyRef          *strawpb.BodyRefFrame
	Routing          RoutingHints
	IngressType      string
	Fingerprint      string
	TimeoutMs        uint64
	Replayable       bool
	CaptureDecision  string
	ResponseBodyMode BodyMode
}

// ValidateRequest parses and validates a RequestEnvelope against config limits.
func ValidateRequest(raw []byte, maxRequestBodyBytes, maxTimeoutMs uint64) (*ValidatedRequest, error) {
	if !utf8.Valid(raw) {
		return nil, invalidUTF8RequestError()
	}

	var env RequestEnvelope

	err := decodeStrict(bytes.NewReader(raw), &env)
	if err != nil {
		return nil, fmt.Errorf("invalid request JSON: %w", err)
	}

	if env.Fingerprint.err != nil {
		return nil, env.Fingerprint.err
	}

	components, err := validateRequestComponents(env, maxRequestBodyBytes, maxTimeoutMs)
	if err != nil {
		return nil, err
	}

	profileValueErr := validateFingerprintProfileValue(env.Fingerprint.value)
	if profileValueErr != nil {
		return nil, profileValueErr
	}

	routing := RoutingHints{}

	if env.Routing != nil {
		err := validateRoutingHints(env.Routing)
		if err != nil {
			return nil, err
		}

		routing = *env.Routing
	}

	return &ValidatedRequest{
		Method:           env.Method,
		URL:              components.URL,
		Headers:          components.Headers,
		BodyData:         components.BodyData,
		BodyReceiptID:    components.BodyReceiptID,
		Routing:          normalizedRoutingHints(routing),
		IngressType:      IngressTypeREST,
		Fingerprint:      env.Fingerprint.value,
		TimeoutMs:        components.TimeoutMs,
		Replayable:       env.Replayable,
		CaptureDecision:  "none",
		ResponseBodyMode: env.ResponseBodyMode,
	}, nil
}

const (
	maxRoutingTags       = 32
	maxRoutingTagBytes   = 64
	maxRoutingValueBytes = 128
)

func validateRoutingHints(hints *RoutingHints) *ValidationError {
	if hints == nil {
		return nil
	}

	err := validateRoutingTags(hints.Tags)
	if err != nil {
		return err
	}

	err = validateRoutingCountry(hints.Country)
	if err != nil {
		return err
	}

	err = validateRoutingValue("routing.region", hints.Region, maxRoutingValueBytes)
	if err != nil {
		return err
	}

	err = validateRoutingValue("routing.ip_type", hints.IPType, maxRoutingValueBytes)
	if err != nil {
		return err
	}

	err = validateRoutingValue("routing.sticky_session_id", hints.StickySessionID, maxRoutingValueBytes)
	if err != nil {
		return err
	}

	return nil
}

func validateRoutingTags(tags []string) *ValidationError {
	if len(tags) > maxRoutingTags {
		return invalidRoutingError("routing.tags cannot contain more than 32 values")
	}

	seen := make(map[string]struct{}, len(tags))

	for _, tag := range tags {
		if tag == "" {
			return invalidRoutingError("routing.tags values must not be empty")
		}

		err := validateRoutingValue("routing.tags", tag, maxRoutingTagBytes)
		if err != nil {
			return err
		}

		if _, exists := seen[tag]; exists {
			return invalidRoutingError("routing.tags must not contain duplicates")
		}

		seen[tag] = struct{}{}
	}

	return nil
}

func validateRoutingCountry(country string) *ValidationError {
	if country == "" {
		return nil
	}

	if len(country) != 2 || !isASCIIAlpha(country[0]) || !isASCIIAlpha(country[1]) {
		return invalidRoutingError("routing.country must be a two-letter ISO country code")
	}

	return nil
}

func normalizedRoutingHints(hints RoutingHints) RoutingHints {
	hints.Country = strings.ToUpper(hints.Country)

	return hints
}

func validateRoutingValue(field, value string, maxBytes int) *ValidationError {
	if value == "" {
		return nil
	}

	if len(value) > maxBytes || strings.TrimSpace(value) != value {
		return invalidRoutingError(fmt.Sprintf("%s must be between 1 and %d bytes without surrounding whitespace", field, maxBytes))
	}

	for _, r := range value {
		if r < 0x21 || r == 0x7f {
			return invalidRoutingError(field + " contains invalid characters")
		}
	}

	return nil
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func invalidRoutingError(message string) *ValidationError {
	return &ValidationError{Code: InvalidRequest, Message: message}
}

func invalidUTF8RequestError() *ValidationError {
	return &ValidationError{Code: InvalidRequest, Message: "fingerprint_profile must contain valid UTF-8"}
}

func validateFingerprintProfileValue(value string) *ValidationError {
	if !utf8.ValidString(value) {
		return unsupportedFingerprintValidationError(projectFingerprintEvidence(value))
	}

	if value == baselineFingerprintEvidence {
		return unsupportedFingerprintValidationError(projectFingerprintEvidence(value))
	}

	return nil
}

func unsupportedFingerprintValidationError(evidence string) *ValidationError {
	return &ValidationError{
		Code:                        UnsupportedFingerprint,
		Message:                     ErrorRegistry[UnsupportedFingerprint].Message,
		RequestedFingerprintProfile: evidence,
	}
}

type requestComponents struct {
	URL           *url.URL
	Headers       []HeaderPair
	BodyData      []byte
	BodyReceiptID string
	TimeoutMs     uint64
}

func validateRequestComponents(env RequestEnvelope, maxRequestBodyBytes, maxTimeoutMs uint64) (requestComponents, error) {
	err := validateMethod(env.Method)
	if err != nil {
		return requestComponents{}, err
	}

	parsedURL, err := validateURL(env.URL)
	if err != nil {
		return requestComponents{}, err
	}

	headers, err := validateHeaders(env.Headers)
	if err != nil {
		return requestComponents{}, err
	}

	bodyData, bodyReceiptID, err := validateBody(env.Body, maxRequestBodyBytes)
	if err != nil {
		return requestComponents{}, err
	}

	if env.ResponseBodyMode != "" && env.ResponseBodyMode != BodyModeInlineBase64 && env.ResponseBodyMode != BodyModeReceipt {
		return requestComponents{}, &ValidationError{Code: InvalidRequest, Message: "response_body_mode must be inline_base64, receipt, or omitted"}
	}

	timeoutMs, err := validateTimeout(env.TimeoutMs, maxTimeoutMs)
	if err != nil {
		return requestComponents{}, err
	}

	return requestComponents{URL: parsedURL, Headers: headers, BodyData: bodyData, BodyReceiptID: bodyReceiptID, TimeoutMs: timeoutMs}, nil
}

func validateMethod(method string) error {
	if method == "" {
		return &ValidationError{Code: InvalidRequest, Message: "method is required"}
	}

	if method != strings.ToUpper(method) {
		return &ValidationError{Code: InvalidRequest, Message: "method must be uppercase"}
	}

	if method == "CONNECT" {
		return &ValidationError{Code: UnsupportedIngressMode, Message: "CONNECT method is not supported for REST requests"}
	}

	if !isKnownHTTPMethod(method) {
		return &ValidationError{Code: InvalidRequest, Message: "method is not a supported HTTP method"}
	}

	return nil
}

func isKnownHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

func validateURL(rawURL string) (*url.URL, error) {
	if rawURL == "" {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url is required"}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url is not a valid URL"}
	}

	if parsed.Scheme != urlSchemeHTTP && parsed.Scheme != urlSchemeHTTPS {
		return nil, &ValidationError{Code: InvalidRequest, Message: fmt.Sprintf("url scheme must be %s or %s", urlSchemeHTTP, urlSchemeHTTPS)}
	}

	if parsed.Fragment != "" {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url fragments are rejected"}
	}

	if parsed.User != nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url userinfo is rejected"}
	}

	if parsed.Host == "" {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url host is empty"}
	}

	if strings.Contains(parsed.Host, "%") {
		return nil, &ValidationError{Code: InvalidRequest, Message: "IPv6 zone identifiers are rejected"}
	}

	err = normalizeParsedURLHost(parsed)
	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func normalizeParsedURLHost(parsed *url.URL) error {
	host, err := normalizeHostname(parsed.Hostname())
	if err != nil {
		return &ValidationError{Code: InvalidRequest, Message: "url host is not a valid hostname"}
	}

	if port := parsed.Port(); port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	} else {
		parsed.Host = host
	}

	return nil
}

func normalizeHostname(host string) (string, error) {
	if strings.TrimSpace(host) == "" {
		return "", &ValidationError{Code: InvalidRequest, Message: "url host is empty"}
	}

	// Canonical IDNA normalization (shared with PrepareSnapshot): the same
	// normalized identity flows to destination-rule matching for every host.
	return config.NormalizeHostPattern(host)
}

func validateHeaders(headers []HeaderPair) ([]HeaderPair, error) {
	if len(headers) > maxRequestHeaderCount {
		return nil, &ValidationError{Code: InvalidRequest, Message: "header count exceeds maximum of 64"}
	}

	var totalBytes int

	for _, h := range headers {
		decodedLen, err := validateHeaderPair(h)
		if err != nil {
			return nil, err
		}

		totalBytes += len(h.Name) + decodedLen

		if totalBytes > maxRequestHeaderBytes {
			return nil, &ValidationError{Code: InvalidRequest, Message: "aggregate header bytes exceed maximum of 16384"}
		}
	}

	return headers, nil
}

func validateHeaderPair(h HeaderPair) (int, error) {
	if len(h.Name) > maxRequestHeaderNameBytes {
		return 0, &ValidationError{Code: InvalidRequest, Message: "header name exceeds maximum length of 64 bytes"}
	}

	if !httpguts.ValidHeaderFieldName(h.Name) {
		return 0, &ValidationError{Code: InvalidRequest, Message: "header name is not a valid HTTP token"}
	}

	if strings.EqualFold(h.Name, headerCanonicalHost) {
		return 0, &ValidationError{Code: InvalidRequest, Message: "client-supplied Host header is rejected"}
	}

	if !netpolicy.InboundHeaderAllowed(h.Name) {
		return 0, &ValidationError{Code: InvalidRequest, Message: "header is not allowed on the inbound path"}
	}

	if strings.ContainsRune(h.Value, '\r') || strings.ContainsRune(h.Value, '\n') {
		return 0, &ValidationError{Code: InvalidRequest, Message: "header values must not contain CR or LF"}
	}

	decoded, err := base64.StdEncoding.DecodeString(h.Value)
	if err != nil {
		return 0, &ValidationError{Code: InvalidRequest, Message: "header value is not valid base64"}
	}

	if !httpguts.ValidHeaderFieldValue(string(decoded)) {
		return 0, &ValidationError{Code: InvalidRequest, Message: "decoded header value is not a valid HTTP field value"}
	}

	return len(decoded), nil
}

func validateBody(body *RequestBody, maxBytes uint64) ([]byte, string, error) {
	if body == nil {
		return nil, "", nil
	}

	mode := body.Mode

	if mode != "" {
		parsed, err := parseBodyMode(string(mode))
		if err != nil {
			return nil, "", &ValidationError{Code: InvalidRequest, Message: "body mode must be inline_base64, receipt, or omitted"}
		}

		mode = parsed
	}

	switch mode {
	case "":
		if body.ReceiptID != "" {
			return nil, "", &ValidationError{Code: InvalidRequest, Message: "receipt_id requires receipt body mode"}
		}

		return nil, "", nil
	case BodyModeReceipt:
		return validateReceiptBody(body)
	case BodyModeInlineBase64:
		return validateInlineBody(body, maxBytes)
	default:
		return nil, "", &ValidationError{Code: InvalidRequest, Message: "body mode must be inline_base64, receipt, or omitted"}
	}
}

func validateReceiptBody(body *RequestBody) ([]byte, string, error) {
	if body.ReceiptID == "" || body.DataBase64 != "" {
		return nil, "", &ValidationError{Code: InvalidRequest, Message: "receipt body requires receipt_id and no inline data"}
	}

	return nil, body.ReceiptID, nil
}

func validateInlineBody(body *RequestBody, maxBytes uint64) ([]byte, string, error) {
	if body.ReceiptID != "" {
		return nil, "", &ValidationError{Code: InvalidRequest, Message: "receipt_id requires receipt body mode"}
	}

	decoded, err := base64.StdEncoding.DecodeString(body.DataBase64)
	if err != nil {
		return nil, "", &ValidationError{Code: InvalidRequest, Message: "body data is not valid base64"}
	}

	if uint64(len(decoded)) > maxBytes {
		return nil, "", &ValidationError{Code: BodyTooLarge, Message: requestBodyExceedsLimit, Details: map[string]string{
			errorDetailDirectionKey:  errorDetailDirectionRequest,
			errorDetailLimitBytesKey: strconv.FormatUint(maxBytes, 10),
		}}
	}

	return decoded, "", nil
}

func validateTimeout(timeoutMs, maxTimeoutMs uint64) (uint64, error) {
	if timeoutMs == 0 {
		return 0, nil
	}

	if timeoutMs < minRequestTimeoutMs {
		return 0, &ValidationError{Code: InvalidRequest, Message: "timeout_ms must be at least 1000"}
	}

	if timeoutMs > maxTimeoutMs {
		return 0, &ValidationError{Code: InvalidRequest, Message: "timeout_ms exceeds maximum"}
	}

	return timeoutMs, nil
}

// ValidationError is a structured validation error.
type ValidationError struct {
	Code                        ErrorCode         `json:"-"`
	Message                     string            `json:"message"`
	Details                     map[string]string `json:"details,omitempty"`
	RequestedFingerprintProfile string            `json:"-"`
}

func (e *ValidationError) Error() string {
	return e.Message
}
