package control

import (
	"encoding/json"
	"net/http"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestErrorRegistryRows(t *testing.T) {
	rows := []struct {
		code       ErrorCode
		name       string
		category   string
		httpStatus int
		retryable  bool
	}{
		{AuthFailure, "auth_failure", errorCategoryClient, http.StatusUnauthorized, false},
		{InvalidRequest, "invalid_request", errorCategoryClient, http.StatusBadRequest, false},
		{DestinationDenied, "destination_denied", errorCategoryClient, http.StatusForbidden, false},
		{HeaderInjectionFailed, "header_injection_failed", errorCategoryClient, http.StatusBadRequest, false},
		{UnsupportedIngressMode, "unsupported_ingress_mode", errorCategoryClient, http.StatusBadRequest, false},
		{RouteNoMatch, "route_no_match", errorCategoryRouting, http.StatusNotFound, false},
		{RouteUnavailable, "route_unavailable", errorCategoryRouting, http.StatusServiceUnavailable, true},
		{StickySessionUnavailable, "sticky_session_unavailable", errorCategoryRouting, http.StatusServiceUnavailable, false},
		{ExecutorCapacityExhausted, "executor_capacity_exhausted", errorCategoryRouting, http.StatusServiceUnavailable, true},
		{AssignmentTimeout, "assignment_timeout", errorCategoryTransport, http.StatusGatewayTimeout, true},
		{WorkerDisconnected, "worker_disconnected", errorCategoryTransport, http.StatusBadGateway, true},
		{TransportUnavailable, "transport_unavailable", errorCategoryTransport, http.StatusGatewayTimeout, true},
		{ProtocolError, "protocol_error", errorCategoryTransport, http.StatusBadGateway, false},
		{TimeoutExceeded, "timeout_exceeded", errorCategoryTransport, http.StatusGatewayTimeout, false},
		{UnsupportedFingerprint, "unsupported_fingerprint", errorCategoryTransport, http.StatusBadRequest, false},
		{UpstreamDNSFailure, "upstream_dns_failure", errorCategoryEgress, http.StatusBadGateway, true},
		{UpstreamTLSFailure, "upstream_tls_failure", errorCategoryEgress, http.StatusBadGateway, true},
		{UpstreamConnectionRefused, "upstream_connection_refused", errorCategoryEgress, http.StatusBadGateway, true},
		{UpstreamConnectTimeout, "upstream_connect_timeout", errorCategoryEgress, http.StatusGatewayTimeout, true},
		{UpstreamReset, "upstream_reset", errorCategoryEgress, http.StatusBadGateway, true},
		{UpstreamProxyFailure, "upstream_proxy_failure", errorCategoryEgress, http.StatusBadGateway, true},
		{StreamUploadAborted, "stream_upload_aborted", errorCategoryStreaming, http.StatusBadGateway, false},
		{StreamDownloadAborted, "stream_download_aborted", errorCategoryStreaming, http.StatusBadGateway, false},
		{BodyRefUnavailable, "body_ref_unavailable", errorCategoryStreaming, http.StatusConflict, false},
		{BodyTooLarge, "body_too_large", errorCategoryStreaming, http.StatusRequestEntityTooLarge, false},
		{ControlInternalError, "control_internal_error", errorCategoryControl, http.StatusInternalServerError, false},
		{ExecutorInternalError, "executor_internal_error", errorCategoryEgress, http.StatusBadGateway, false},
		{Cancelled, "cancelled", errorCategoryClient, statusClientClosedRequest, false},
	}

	if len(rows) != len(ErrorRegistry) {
		t.Fatalf("test table has %d rows, registry has %d entries", len(rows), len(ErrorRegistry))
	}

	for _, row := range rows {
		entry, ok := ErrorRegistry[row.code]
		if !ok {
			t.Errorf("%s (%d): missing registry entry", row.name, row.code)

			continue
		}

		if entry.Code != row.name {
			t.Errorf("%d: code name = %q, want %q", row.code, entry.Code, row.name)
		}

		if entry.Category != row.category {
			t.Errorf("%s: category = %q, want %q", row.name, entry.Category, row.category)
		}

		if entry.HTTPStatus != row.httpStatus {
			t.Errorf("%s: http = %d, want %d", row.name, entry.HTTPStatus, row.httpStatus)
		}

		if entry.Retryable != row.retryable {
			t.Errorf("%s: retryable = %v, want %v", row.name, entry.Retryable, row.retryable)
		}
	}
}

func TestOriginStatusPassthroughIsNotErrorResponse(t *testing.T) {
	for _, originStatus := range []int{404, 429, 500, 502} {
		envelope := SuccessResponse{
			RequestID: "req_origin",
			Status:    originStatus,
			Body:      ResponseBody{Mode: handlerTestInlineBase64},
		}

		raw, err := json.Marshal(envelope)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}

		var decoded map[string]any

		err = json.Unmarshal(raw, &decoded)
		if err != nil {
			t.Fatalf("unmarshal: %v", err)
		}

		if got := int(decoded["status"].(float64)); got != originStatus {
			t.Errorf("envelope status = %d, want %d", got, originStatus)
		}

		for _, errField := range []string{"category", "code", "retryable"} {
			if _, present := decoded[errField]; present {
				t.Errorf("origin %d envelope leaked ErrorResponse field %q", originStatus, errField)
			}
		}
	}
}

func TestExecutorEmittableSetMatchesContract(t *testing.T) {
	want := map[strawpb.ErrorCode]struct{}{
		strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED:          {},
		strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED:            {},
		strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT:     {},
		strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE:        {},
		strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE:        {},
		strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED: {},
		strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECT_TIMEOUT:    {},
		strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET:              {},
		strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE:      {},
		strawpb.ErrorCode_ERROR_CODE_STREAM_UPLOAD_ABORTED:       {},
		strawpb.ErrorCode_ERROR_CODE_STREAM_DOWNLOAD_ABORTED:     {},
		strawpb.ErrorCode_ERROR_CODE_BODY_REF_UNAVAILABLE:        {},
		strawpb.ErrorCode_ERROR_CODE_BODY_TOO_LARGE:              {},
		strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR:     {},
	}

	for code := range want {
		mapped, violation := ValidateExecutorError(code)
		if violation || mapped != code {
			t.Errorf("emittable code %v: mapped=%v violation=%v, want pass-through", code, mapped, violation)
		}
	}

	for num := range strawpb.ErrorCode_name {
		code := strawpb.ErrorCode(num)
		if _, emittable := want[code]; emittable {
			continue
		}

		mapped, violation := ValidateExecutorError(code)
		if !violation || mapped != strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR {
			t.Errorf("non-emittable code %v: mapped=%v violation=%v, want executor_internal_error violation", code, mapped, violation)
		}
	}
}
