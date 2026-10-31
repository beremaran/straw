package straw

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var errInvalidEnum = errors.New("invalid REST enum value")

// BodyMode identifies how a request or response body is transported.
type BodyMode string

// Body mode values accepted by the REST API.
const (
	BodyModeInlineBase64 BodyMode = "inline_base64"
	BodyModeReceipt      BodyMode = "receipt"
)

// ParseBodyMode validates a body mode received from the REST API.
func ParseBodyMode(value string) (BodyMode, error) {
	mode := BodyMode(value)
	switch mode {
	case BodyModeInlineBase64, BodyModeReceipt:
		return mode, nil
	default:
		return "", fmt.Errorf("%w: body mode %q", errInvalidEnum, value)
	}
}

// UnmarshalJSON parses a body mode and rejects unknown values.
func (m *BodyMode) UnmarshalJSON(data []byte) error {
	var value string

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decode body mode: %w", err)
	}

	if value == "" {
		*m = ""

		return nil
	}

	parsed, err := ParseBodyMode(value)
	if err != nil {
		return err
	}

	*m = parsed

	return nil
}

// MarshalJSON writes the REST body mode value.
func (m BodyMode) MarshalJSON() ([]byte, error) {
	if m == "" {
		return []byte(`""`), nil
	}

	_, err := ParseBodyMode(string(m))
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(string(m))
	if err != nil {
		return nil, fmt.Errorf("encode body mode: %w", err)
	}

	return raw, nil
}

// ReceiptDirection identifies the kind of body stored by a receipt.
type ReceiptDirection string

// Receipt direction values supported by the REST API.
const (
	ReceiptDirectionRequest  ReceiptDirection = "request"
	ReceiptDirectionResponse ReceiptDirection = "response"
)

// ParseReceiptDirection validates a direction received from the REST API.
func ParseReceiptDirection(value string) (ReceiptDirection, error) {
	direction := ReceiptDirection(value)
	switch direction {
	case ReceiptDirectionRequest, ReceiptDirectionResponse:
		return direction, nil
	default:
		return "", fmt.Errorf("%w: receipt direction %q", errInvalidEnum, value)
	}
}

// UnmarshalJSON parses a receipt direction and rejects unknown values.
func (d *ReceiptDirection) UnmarshalJSON(data []byte) error {
	var value string

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decode receipt direction: %w", err)
	}

	parsed, err := ParseReceiptDirection(value)
	if err != nil {
		return err
	}

	*d = parsed

	return nil
}

// MarshalJSON writes the REST receipt direction value.
func (d ReceiptDirection) MarshalJSON() ([]byte, error) {
	_, err := ParseReceiptDirection(string(d))
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(string(d))
	if err != nil {
		return nil, fmt.Errorf("encode receipt direction: %w", err)
	}

	return raw, nil
}

// ReceiptState identifies one state in the receipt lifecycle.
type ReceiptState string

// Receipt state values supported by the REST API.
const (
	ReceiptStateUploading ReceiptState = "uploading"
	ReceiptStateVerifying ReceiptState = "verifying"
	ReceiptStateVerified  ReceiptState = "verified"
	ReceiptStateAssigned  ReceiptState = "assigned"
	ReceiptStateConsumed  ReceiptState = "consumed"
	ReceiptStateRejected  ReceiptState = "rejected"
	ReceiptStateCancelled ReceiptState = "cancelled"
	ReceiptStateExpired   ReceiptState = "expired"
)

// ParseReceiptState validates a state received from the REST API.
func ParseReceiptState(value string) (ReceiptState, error) {
	state := ReceiptState(value)
	switch state {
	case ReceiptStateUploading, ReceiptStateVerifying, ReceiptStateVerified, ReceiptStateAssigned, ReceiptStateConsumed, ReceiptStateRejected, ReceiptStateCancelled, ReceiptStateExpired:
		return state, nil
	default:
		return "", fmt.Errorf("%w: receipt state %q", errInvalidEnum, value)
	}
}

// UnmarshalJSON parses a receipt state and rejects unknown values.
func (s *ReceiptState) UnmarshalJSON(data []byte) error {
	var value string

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decode receipt state: %w", err)
	}

	parsed, err := ParseReceiptState(value)
	if err != nil {
		return err
	}

	*s = parsed

	return nil
}

// MarshalJSON writes the REST receipt state value.
func (s ReceiptState) MarshalJSON() ([]byte, error) {
	_, err := ParseReceiptState(string(s))
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(string(s))
	if err != nil {
		return nil, fmt.Errorf("encode receipt state: %w", err)
	}

	return raw, nil
}

// Request is the JSON envelope for POST /api/v1/requests.
type Request struct {
	Method             string        `json:"method"`
	URL                string        `json:"url"`
	Headers            []Header      `json:"headers,omitempty"`
	Body               *RequestBody  `json:"body,omitempty"`
	Routing            *RoutingHints `json:"routing,omitempty"`
	FingerprintProfile string        `json:"fingerprint_profile,omitempty"`
	TimeoutMs          uint64        `json:"timeout_ms,omitempty"`
	// Replayable is retained as a bool for source compatibility. For GET,
	// HEAD, and OPTIONS, its false zero value means "use the client default"
	// unless ReplayableOverride is provided.
	Replayable bool `json:"replayable"`
	// ReplayableOverride supplies presence-sensitive replayability. Set it to
	// BoolPtr(false) to explicitly disable replayability for a method that is
	// replayable by default.
	ReplayableOverride *bool    `json:"-"`
	ResponseBodyMode   BodyMode `json:"response_body_mode,omitempty"`
}

// RoutingHints constrain routing-rule matching and worker selection for one request.
type RoutingHints struct {
	Tags            []string `json:"tags,omitempty"`
	Country         string   `json:"country,omitempty"`
	Region          string   `json:"region,omitempty"`
	IPType          string   `json:"ip_type,omitempty"`
	StickySessionID string   `json:"sticky_session_id,omitempty"`
}

// BoolPtr returns a pointer to value for presence-sensitive optional fields.
func BoolPtr(value bool) *bool {
	return &value
}

// Header carries one ordered HTTP header value as base64-encoded bytes.
type Header struct {
	Name        string `json:"name"`
	ValueBase64 string `json:"value_base64"`
}

// RequestBody carries an inline base64-encoded request body.
type RequestBody struct {
	Mode       BodyMode `json:"mode"`
	DataBase64 string   `json:"data_base64,omitempty"`
	ReceiptID  string   `json:"receipt_id,omitempty"`
}

// Response is the Straw success envelope. Status is the upstream HTTP status;
// the outer API HTTP status only says whether Straw transported the request.
type Response struct {
	RequestID string       `json:"request_id"`
	Status    int          `json:"status"`
	Headers   []Header     `json:"headers,omitempty"`
	Body      ResponseBody `json:"body"`
	Timing    Timing       `json:"timing"`
}

// ResponseBody carries the upstream response body as base64-encoded bytes.
type ResponseBody struct {
	Mode       BodyMode `json:"mode"`
	DataBase64 string   `json:"data_base64,omitempty"`
	Truncated  bool     `json:"truncated"`
	ReceiptID  string   `json:"receipt_id,omitempty"`
	SizeBytes  uint64   `json:"size_bytes,omitempty"`
	SHA256Hex  string   `json:"sha256_hex,omitempty"`
}

// Receipt is a durable request or response body and its lifecycle state.
type Receipt struct {
	ReceiptID          string           `json:"receipt_id"`
	Direction          ReceiptDirection `json:"direction"`
	State              ReceiptState     `json:"state"`
	SizeBytes          int64            `json:"size_bytes"`
	SHA256Hex          string           `json:"sha256_hex"`
	StatusURL          string           `json:"status_url"`
	PartUploadTemplate string           `json:"part_upload_template,omitempty"`
	CompleteURL        string           `json:"complete_url,omitempty"`
	DownloadURL        string           `json:"download_url,omitempty"`
}

// CreateReceiptInput declares the final object before upload begins.
type CreateReceiptInput struct {
	Direction      ReceiptDirection `json:"direction"`
	SizeBytes      int64            `json:"size_bytes"`
	SHA256Hex      string           `json:"sha256_hex"`
	IdempotencyKey string           `json:"idempotency_key,omitempty"`
}

// Timing reports request phase durations in milliseconds.
type Timing struct {
	RoutingMs    int64 `json:"routing_ms"`
	AssignmentMs int64 `json:"assignment_ms"`
	EgressMs     int64 `json:"egress_ms"`
	TotalMs      int64 `json:"total_ms"`
}

// ErrorResponse is Straw's public error envelope.
type ErrorResponse struct {
	Category       string            `json:"category"`
	Code           string            `json:"code"`
	Message        string            `json:"message"`
	Retryable      bool              `json:"retryable"`
	RequestID      string            `json:"request_id"`
	TimeoutType    string            `json:"timeout_type,omitempty"`
	RetryAfterMs   int64             `json:"retry_after_ms,omitempty"`
	UpstreamStatus *uint32           `json:"upstream_status,omitempty"`
	Details        map[string]string `json:"details,omitempty"`
}

// APIError wraps a non-200 Straw API response and its parsed error envelope.
type APIError struct {
	HTTPStatus int
	Response   ErrorResponse
}

func (e *APIError) Error() string {
	if e.Response.Message == "" {
		return e.Response.Code
	}

	return e.Response.Message
}

// MarshalJSON emits the REST request shape and applies the method default
// without mutating the request. Avoiding mutation keeps one Request safe to
// serialize concurrently when its caller does not mutate its fields.
func (r Request) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(struct {
		Method             string        `json:"method"`
		URL                string        `json:"url"`
		Headers            []Header      `json:"headers,omitempty"`
		Body               *RequestBody  `json:"body,omitempty"`
		Routing            *RoutingHints `json:"routing,omitempty"`
		FingerprintProfile string        `json:"fingerprint_profile,omitempty"`
		TimeoutMs          uint64        `json:"timeout_ms,omitempty"`
		Replayable         bool          `json:"replayable"`
		ResponseBodyMode   BodyMode      `json:"response_body_mode,omitempty"`
	}{
		Method:             r.Method,
		URL:                r.URL,
		Headers:            r.Headers,
		Body:               r.Body,
		Routing:            r.Routing,
		FingerprintProfile: r.FingerprintProfile,
		TimeoutMs:          r.TimeoutMs,
		Replayable:         r.effectiveReplayable(),
		ResponseBodyMode:   r.ResponseBodyMode,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	return data, nil
}

func (r Request) effectiveReplayable() bool {
	if r.ReplayableOverride != nil {
		return *r.ReplayableOverride
	}

	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}

	return r.Replayable
}
