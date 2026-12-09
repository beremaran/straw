package control

import (
	"errors"
	"fmt"
	"io"
	"net/url"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

const (
	urlSchemeHTTP               = "http"
	urlSchemeHTTPS              = "https"
	maxFingerprintEvidenceBytes = 64
)

type BodyMode string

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
type HeaderPair struct {
	Name  string `json:"name"`
	Value string `json:"value_base64"`
}
type RequestBody struct {
	Mode       BodyMode `json:"mode"`
	DataBase64 string   `json:"data_base64,omitempty"`
	ReceiptID  string   `json:"receipt_id,omitempty"`
}
type RoutingHints struct {
	Tags            []string `json:"tags,omitempty"`
	Country         string   `json:"country,omitempty"`
	Region          string   `json:"region,omitempty"`
	IPType          string   `json:"ip_type,omitempty"`
	StickySessionID string   `json:"sticky_session_id,omitempty"`
}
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
