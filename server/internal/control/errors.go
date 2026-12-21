package control

import (
	"net/http"

	"github.com/beremaran/straw/server/internal/errorcode"
)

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

type ErrorCode int

const (
	statusBadRequest            = http.StatusBadRequest
	statusUnauthorized          = http.StatusUnauthorized
	statusForbidden             = http.StatusForbidden
	statusNotFound              = http.StatusNotFound
	statusTooManyRequests       = http.StatusTooManyRequests
	statusInternalServerError   = http.StatusInternalServerError
	statusBadGateway            = http.StatusBadGateway
	statusServiceUnavailable    = http.StatusServiceUnavailable
	statusGatewayTimeout        = http.StatusGatewayTimeout
	statusRequestEntityTooLarge = http.StatusRequestEntityTooLarge
	statusTooEarly              = http.StatusTooEarly
	statusClientClosedRequest   = 499

	errorDetailDirectionKey  = "direction"
	errorDetailLimitBytesKey = "limit_bytes"

	errorCategoryClient    = "client"
	errorCategoryRouting   = "routing"
	errorCategoryTransport = "transport"
	errorCategoryEgress    = "egress"
	errorCategoryStreaming = "streaming"
	errorCategoryControl   = "control"
)

const (
	AuthFailure ErrorCode = 1

	InvalidRequest ErrorCode = 6

	DestinationDenied ErrorCode = 7

	HeaderInjectionFailed ErrorCode = 8

	UnsupportedIngressMode ErrorCode = 10

	RouteNoMatch ErrorCode = 100

	RouteUnavailable ErrorCode = 101

	StickySessionUnavailable ErrorCode = 102

	ExecutorCapacityExhausted ErrorCode = 103

	AssignmentTimeout ErrorCode = 200

	WorkerDisconnected ErrorCode = 201

	TransportUnavailable ErrorCode = 202

	ProtocolError ErrorCode = 203

	TimeoutExceeded ErrorCode = 204

	UnsupportedFingerprint ErrorCode = 205

	UpstreamDNSFailure ErrorCode = 300

	UpstreamTLSFailure ErrorCode = 301

	UpstreamConnectionRefused ErrorCode = 302

	UpstreamConnectTimeout ErrorCode = 303

	UpstreamReset ErrorCode = 304

	UpstreamProxyFailure ErrorCode = 305

	StreamUploadAborted ErrorCode = 400

	StreamDownloadAborted ErrorCode = 401

	BodyRefUnavailable ErrorCode = 402

	BodyTooLarge ErrorCode = 403

	ControlInternalError ErrorCode = 500

	ExecutorInternalError ErrorCode = 501

	Cancelled ErrorCode = 502
)

var ErrorRegistry = map[ErrorCode]ErrorEntry{
	AuthFailure:               {Category: errorCategoryClient, Code: errorcode.AuthFailure, Message: "Invalid deployment token", Retryable: false, HTTPStatus: statusUnauthorized},
	InvalidRequest:            {Category: errorCategoryClient, Code: errorcode.InvalidRequest, Message: "Malformed request or missing business fields", Retryable: false, HTTPStatus: statusBadRequest},
	DestinationDenied:         {Category: errorCategoryClient, Code: errorcode.DestinationDenied, Message: "Deny rule matched", Retryable: false, HTTPStatus: statusForbidden},
	HeaderInjectionFailed:     {Category: errorCategoryClient, Code: errorcode.HeaderInjectionFailed, Message: "Resolved injection invalid", Retryable: false, HTTPStatus: statusBadRequest},
	UnsupportedIngressMode:    {Category: errorCategoryClient, Code: errorcode.UnsupportedIngressMode, Message: "Unsupported mode for endpoint or route", Retryable: false, HTTPStatus: statusBadRequest},
	RouteNoMatch:              {Category: errorCategoryRouting, Code: errorcode.RouteNoMatch, Message: "No rule matched", Retryable: false, HTTPStatus: statusNotFound},
	RouteUnavailable:          {Category: errorCategoryRouting, Code: errorcode.RouteUnavailable, Message: "Rule matched but no eligible executor", Retryable: true, HTTPStatus: statusServiceUnavailable},
	StickySessionUnavailable:  {Category: errorCategoryRouting, Code: errorcode.StickySessionUnavailable, Message: "Sticky target unavailable and fallback not allowed", Retryable: false, HTTPStatus: statusServiceUnavailable},
	ExecutorCapacityExhausted: {Category: errorCategoryRouting, Code: errorcode.ExecutorCapacityExhausted, Message: "All eligible executors at capacity", Retryable: true, HTTPStatus: statusServiceUnavailable},
	AssignmentTimeout:         {Category: errorCategoryTransport, Code: errorcode.AssignmentTimeout, Message: "No AssignAck before timeout", Retryable: true, HTTPStatus: statusGatewayTimeout},
	WorkerDisconnected:        {Category: errorCategoryTransport, Code: errorcode.WorkerDisconnected, Message: "Worker lost mid-request", Retryable: true, HTTPStatus: statusBadGateway},
	TransportUnavailable:      {Category: errorCategoryTransport, Code: errorcode.TransportUnavailable, Message: "NATS unavailable", Retryable: true, HTTPStatus: statusGatewayTimeout},
	ProtocolError:             {Category: errorCategoryTransport, Code: errorcode.ProtocolError, Message: "Invalid frame or sequence", Retryable: false, HTTPStatus: statusBadGateway},
	TimeoutExceeded:           {Category: errorCategoryTransport, Code: errorcode.TimeoutExceeded, Message: "Request deadline exceeded", Retryable: false, HTTPStatus: statusGatewayTimeout},
	UnsupportedFingerprint:    {Category: errorCategoryTransport, Code: errorcode.UnsupportedFingerprint, Message: "Executor cannot apply requested preset", Retryable: false, HTTPStatus: statusBadRequest},
	UpstreamDNSFailure:        {Category: errorCategoryEgress, Code: errorcode.UpstreamDNSFailure, Message: "DNS resolution failed for target host", Retryable: true, HTTPStatus: statusBadGateway},
	UpstreamTLSFailure:        {Category: errorCategoryEgress, Code: errorcode.UpstreamTLSFailure, Message: "TLS handshake or certificate failure", Retryable: true, HTTPStatus: statusBadGateway},
	UpstreamConnectionRefused: {Category: errorCategoryEgress, Code: errorcode.UpstreamConnectionRefused, Message: "Connection refused", Retryable: true, HTTPStatus: statusBadGateway},
	UpstreamConnectTimeout:    {Category: errorCategoryEgress, Code: errorcode.UpstreamConnectTimeout, Message: "Could not connect before timeout", Retryable: true, HTTPStatus: statusGatewayTimeout},
	UpstreamReset:             {Category: errorCategoryEgress, Code: errorcode.UpstreamReset, Message: "Upstream closed or reset before complete response", Retryable: true, HTTPStatus: statusBadGateway},
	UpstreamProxyFailure:      {Category: errorCategoryEgress, Code: errorcode.UpstreamProxyFailure, Message: "Configured upstream proxy failed", Retryable: true, HTTPStatus: statusBadGateway},
	StreamUploadAborted:       {Category: errorCategoryStreaming, Code: errorcode.StreamUploadAborted, Message: "Upload interrupted", Retryable: false, HTTPStatus: statusBadGateway},
	StreamDownloadAborted:     {Category: errorCategoryStreaming, Code: errorcode.StreamDownloadAborted, Message: "Download interrupted", Retryable: false, HTTPStatus: statusBadGateway},
	BodyRefUnavailable:        {Category: errorCategoryStreaming, Code: errorcode.BodyRefUnavailable, Message: "Receipt body is unavailable or not eligible", Retryable: false, HTTPStatus: http.StatusConflict},
	BodyTooLarge:              {Category: errorCategoryStreaming, Code: errorcode.BodyTooLarge, Message: "Request or response exceeds configured limit", Retryable: false, HTTPStatus: http.StatusRequestEntityTooLarge},
	ControlInternalError:      {Category: errorCategoryControl, Code: errorcode.ControlInternalError, Message: "Unexpected internal failure", Retryable: false, HTTPStatus: statusInternalServerError},
	ExecutorInternalError:     {Category: errorCategoryEgress, Code: errorcode.ExecutorInternalError, Message: "Unexpected executor failure", Retryable: false, HTTPStatus: statusBadGateway},
	Cancelled:                 {Category: errorCategoryClient, Code: errorcode.Cancelled, Message: "Request cancelled", Retryable: false, HTTPStatus: statusClientClosedRequest},
}

type ErrorEntry struct {
	Category   string `json:"category"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Retryable  bool   `json:"retryable"`
	HTTPStatus int    `json:"-"`
}

func ErrorResponseFromCode(code ErrorCode, requestID string, extraDetails map[string]string) ErrorResponse {
	entry, ok := ErrorRegistry[code]
	if !ok {
		entry = ErrorRegistry[ControlInternalError]
		entry.Message = "Unknown error code"
	}

	resp := ErrorResponse{
		Category:  entry.Category,
		Code:      entry.Code,
		Message:   entry.Message,
		Retryable: entry.Retryable,
		RequestID: requestID,
	}
	if len(extraDetails) > 0 {
		resp.Details = extraDetails
	}

	return resp
}

func WriteError(w http.ResponseWriter, status int, err ErrorResponse) {
	writeJSON(w, status, err)
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	requestID, _ := generateRequestID()

	WriteError(w, status, ErrorResponse{
		Category:  errorCategoryControl,
		Code:      code,
		Message:   message,
		RequestID: requestID,
	})
}

func WriteValidationError(w http.ResponseWriter, requestID string, verr *ValidationError) {
	entry, ok := ErrorRegistry[verr.Code]
	if !ok {
		entry = ErrorRegistry[InvalidRequest]
	}

	WriteError(w, entry.HTTPStatus, ErrorResponse{
		Category:  "client",
		Code:      entry.Code,
		Message:   verr.Message,
		Retryable: false,
		RequestID: requestID,
		Details:   verr.Details,
	})
}
