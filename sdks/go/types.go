package straw

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var errInvalidEnum = errors.New("invalid REST enum value")

type Request struct {
	Method             string        `json:"method"`
	URL                string        `json:"url"`
	Headers            []Header      `json:"headers,omitempty"`
	Body               *RequestBody  `json:"body,omitempty"`
	Routing            *RoutingHints `json:"routing,omitempty"`
	FingerprintProfile string        `json:"fingerprint_profile,omitempty"`
	TimeoutMs          uint64        `json:"timeout_ms,omitempty"`

	Replayable       *bool    `json:"replayable,omitempty"`
	ResponseBodyMode BodyMode `json:"response_body_mode,omitempty"`
}
type RoutingHints struct {
	Tags            []string `json:"tags,omitempty"`
	Country         string   `json:"country,omitempty"`
	Region          string   `json:"region,omitempty"`
	IPType          string   `json:"ip_type,omitempty"`
	StickySessionID string   `json:"sticky_session_id,omitempty"`
}

func BoolPtr(value bool) *bool {
	return &value
}

type Header struct {
	Name        string `json:"name"`
	ValueBase64 string `json:"value_base64"`
}
type RequestBody struct {
	Mode       BodyMode `json:"mode"`
	DataBase64 string   `json:"data_base64,omitempty"`
	ReceiptID  string   `json:"receipt_id,omitempty"`
}
type Response struct {
	RequestID string       `json:"request_id"`
	Status    int          `json:"status"`
	Headers   []Header     `json:"headers,omitempty"`
	Body      ResponseBody `json:"body"`
	Timing    Timing       `json:"timing"`
}
type ResponseBody struct {
	Mode       BodyMode `json:"mode"`
	DataBase64 string   `json:"data_base64,omitempty"`
	Truncated  bool     `json:"truncated"`
	ReceiptID  string   `json:"receipt_id,omitempty"`
	SizeBytes  uint64   `json:"size_bytes,omitempty"`
	SHA256Hex  string   `json:"sha256_hex,omitempty"`
}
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
type CreateReceiptInput struct {
	Direction      ReceiptDirection `json:"direction"`
	SizeBytes      int64            `json:"size_bytes"`
	SHA256Hex      string           `json:"sha256_hex"`
	IdempotencyKey string           `json:"idempotency_key,omitempty"`
}
type Timing struct {
	RoutingMs    int64 `json:"routing_ms"`
	AssignmentMs int64 `json:"assignment_ms"`
	EgressMs     int64 `json:"egress_ms"`
	TotalMs      int64 `json:"total_ms"`
}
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

func (r Request) MarshalJSON() ([]byte, error) {
	if r.Replayable == nil {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			r.Replayable = BoolPtr(true)
		}
	}

	type requestAlias Request

	data, err := json.Marshal(requestAlias(r))
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	return data, nil
}
