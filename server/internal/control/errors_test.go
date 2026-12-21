package control

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/beremaran/straw/sdks/go/egressproto"
)

func TestWriteJSONMarshalingFailureUsesCommonErrorEnvelope(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, make(chan int))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	var response ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if response.Code != ErrorRegistry[ControlInternalError].Code || response.RequestID == "" {
		t.Fatalf("error response = %+v", response)
	}
}

func TestFrameChunkSizeClampsLargeLimitsToBodyLength(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		limit uint64
		want  int
	}{
		{name: "zero means no limit", limit: 0, want: 8},
		{name: "smaller limit", limit: 3, want: 3},
		{name: "larger limit", limit: 9, want: 8},
		{name: "maximum limit", limit: ^uint64(0), want: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frameChunkSize(8, tt.limit); got != tt.want {
				t.Fatalf("frameChunkSize(8, %d) = %d, want %d", tt.limit, got, tt.want)
			}
		})
	}
}

func TestUint64FromIntPreservesNonnegativeSizes(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		value int
		want  uint64
	}{{value: -1, want: 0}, {value: 0, want: 0}, {value: 7, want: 7}} {
		if got := egressproto.Uint64FromInt(tt.value); got != tt.want {
			t.Errorf("egressproto.Uint64FromInt(%d) = %d, want %d", tt.value, got, tt.want)
		}
	}
}

func TestWriteValidationErrorUsesRegistryCodeAndStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code       ErrorCode
		httpStatus int
	}{
		{InvalidRequest, http.StatusBadRequest},
		{DestinationDenied, http.StatusForbidden},
		{BodyTooLarge, http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(ErrorRegistry[tt.code].Code, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			WriteValidationError(rec, "req_abc123", &ValidationError{Code: tt.code, Message: "validation failed"})

			if rec.Code != tt.httpStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.httpStatus)
			}

			var response ErrorResponse
			err := json.Unmarshal(rec.Body.Bytes(), &response)
			if err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if response.Code != ErrorRegistry[tt.code].Code || response.Message != "validation failed" || response.RequestID != "req_abc123" {
				t.Fatalf("response = %+v, want registered code and preserved message/request ID", response)
			}
		})
	}
}

func TestErrorResponseIsPublicSafe(t *testing.T) {
	resp := ErrorResponseFromCode(BodyTooLarge, "req_abc123", map[string]string{
		errorDetailDirectionKey:  errorDetailDirectionRequest,
		errorDetailLimitBytesKey: strconv.Itoa(1048576),
	})

	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any

	err = json.Unmarshal(raw, &decoded)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	for _, forbidden := range []string{"worker_id", "session_id"} {
		if _, present := decoded[forbidden]; present {
			t.Errorf("ErrorResponse exposes forbidden field %q", forbidden)
		}
	}

	if decoded["request_id"] != "req_abc123" {
		t.Errorf("request_id = %v, want req_abc123", decoded["request_id"])
	}

	details, ok := decoded["details"].(map[string]any)
	if !ok {
		t.Fatalf("details missing or wrong type: %v", decoded["details"])
	}

	for key, value := range details {
		if _, isString := value.(string); !isString {
			t.Errorf("details[%q] = %v is not a string", key, value)
		}
	}
}

func TestErrorResponseFallbackAndOmissions(t *testing.T) {
	resp := ErrorResponseFromCode(ErrorCode(99999), "req_x", nil)
	if resp.Code != ErrorRegistry[ControlInternalError].Code || resp.Category != errorCategoryControl {
		t.Fatalf("unknown code fallback = %+v, want control_internal_error", resp)
	}

	raw, err := json.Marshal(ErrorResponseFromCode(AuthFailure, "req_y", nil))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any

	err = json.Unmarshal(raw, &decoded)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if _, present := decoded["retry_after_ms"]; present {
		t.Errorf("retry_after_ms should be omitted when not set")
	}

	if _, present := decoded["details"]; present {
		t.Errorf("details should be omitted when empty")
	}
}
