package control

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/logging"
)

const (
	maxHandlerBodyBytes  = 4 << 20
	receiptFinishTimeout = 5 * time.Second
)

type RequestHandler struct {
	maxRequestBodyBytes uint64
	maxTimeoutMs        uint64
	authenticator       *Authenticator
	dispatcher          RequestDispatcher
	configCache         *ConfigCache
	receipts            RequestReceiptPreparer
}
type RequestReceiptPreparer interface {
	PrepareRequest(ctx context.Context, deploymentID, receiptID, requestID string) (*strawpb.BodyRefFrame, error)
	FinishRequest(ctx context.Context, deploymentID, receiptID, requestID string, consumed bool) error
}

var errRequestHandlerDependencies = errors.New("request handler dependencies are required")

func NewRequestHandler(maxRequestBodyBytes, maxTimeoutMs uint64, auth *Authenticator, dispatcher RequestDispatcher, cache *ConfigCache, receipts RequestReceiptPreparer) (*RequestHandler, error) {
	if auth == nil || dispatcher == nil || cache == nil {
		return nil, errRequestHandlerDependencies
	}

	return &RequestHandler{
		maxRequestBodyBytes: maxRequestBodyBytes,
		maxTimeoutMs:        maxTimeoutMs,
		authenticator:       auth,
		dispatcher:          dispatcher,
		configCache:         cache,
		receipts:            receipts,
	}, nil
}

func (h *RequestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestID, err := generateRequestID()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrorResponseFromCode(ControlInternalError, "", nil))

		return
	}

	traceID, _ := logging.NewTraceID()

	identity, err := h.authenticate(r)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, ErrorResponseFromCode(AuthFailure, requestID, nil))

		return
	}

	body, err := readRequestBody(r)
	if err != nil {
		WriteValidationError(w, requestID, &ValidationError{Code: InvalidRequest, Message: "request body is required and must be JSON"})

		return
	}

	validated, err := ValidateRequest(body, h.maxRequestBodyBytes, h.effectiveMaxTimeout())
	if err != nil {
		if validationErr, ok := errors.AsType[*ValidationError](err); ok {
			WriteValidationError(w, requestID, validationErr)
		} else {
			WriteError(w, http.StatusBadRequest, ErrorResponseFromCode(InvalidRequest, requestID, nil))
		}

		return
	}

	prepareErr := h.prepareReceipt(r.Context(), requestID, validated)
	if prepareErr != nil {
		writePipelineError(w, requestID, prepareErr)

		return
	}

	response, dispatchErr := h.dispatcher.Dispatch(r.Context(), DispatchInput{
		RequestID: requestID,
		TraceID:   traceID,
		Identity:  identity,
		Request:   validated,
	})
	if dispatchErr != nil {
		h.finishReceipt(r.Context(), requestID, validated, false)
		writePipelineError(w, requestID, dispatchErr)

		return
	}

	h.finishReceipt(r.Context(), requestID, validated, true)
	writeJSON(w, http.StatusOK, response)
}

type SuccessResponse struct {
	RequestID string        `json:"request_id"`
	Status    int           `json:"status"`
	Headers   []HeaderPair  `json:"headers,omitempty"`
	Body      ResponseBody  `json:"body"`
	Timing    RequestTiming `json:"timing"`

	ResponseSizeBytes          uint64 `json:"-"`
	SelectedFingerprintProfile string `json:"-"`
	ExecutedFingerprintProfile string `json:"-"`
}
type ResponseBody struct {
	Mode       BodyMode `json:"mode"`
	DataBase64 string   `json:"data_base64,omitempty"`
	ReceiptID  string   `json:"receipt_id,omitempty"`
	SizeBytes  uint64   `json:"size_bytes,omitempty"`
	SHA256Hex  string   `json:"sha256_hex,omitempty"`
}
type RequestTiming struct {
	RoutingMs    int64 `json:"routing_ms"`
	AssignmentMs int64 `json:"assignment_ms"`
	EgressMs     int64 `json:"egress_ms"`
	TotalMs      int64 `json:"total_ms"`
}

func generateRequestID() (string, error) {
	return generateRequestIDFrom(rand.Reader)
}

func generateRequestIDFrom(reader io.Reader) (string, error) {
	var value [16]byte

	_, err := io.ReadFull(reader, value[:])
	if err != nil {
		return "", fmt.Errorf("generate request ID: %w", err)
	}

	return "req_" + hex.EncodeToString(value[:]), nil
}
