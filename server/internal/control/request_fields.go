package control

import (
	"encoding/base64"
	"strconv"
	"strings"

	"golang.org/x/net/http/httpguts"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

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

type ValidationError struct {
	Code                        ErrorCode         `json:"-"`
	Message                     string            `json:"message"`
	Details                     map[string]string `json:"details,omitempty"`
	RequestedFingerprintProfile string            `json:"-"`
}

func (e *ValidationError) Error() string {
	return e.Message
}
