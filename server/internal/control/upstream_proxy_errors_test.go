package control

import (
	"encoding/json"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

func TestDispatchEnvelopeMinorValidation(t *testing.T) {
	t.Parallel()

	env := &strawpb.Envelope{
		ProtocolMajor: ProtocolMajor, ProtocolMinor: 1, Attempt: defaultRequestAttempt,
		Payload: &strawpb.Envelope_StreamFrame{StreamFrame: &strawpb.StreamFrame{StreamSeq: 1, Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}},
	}
	raw, err := sdkegress.MarshalEnvelope(env)
	if err != nil {
		t.Fatal(err)
	}
	if decodeDispatchFrame(raw, 1) == nil {
		t.Fatal("matching minor response rejected")
	}
	if decodeDispatchFrame(raw, 2) != nil {
		t.Fatal("mismatched minor response accepted")
	}

	env.Attempt++
	raw, err = sdkegress.MarshalEnvelope(env)
	if err != nil {
		t.Fatal(err)
	}
	if decodeDispatchFrame(raw, 1) != nil {
		t.Fatal("mismatched attempt response accepted")
	}
	env.Attempt = defaultRequestAttempt

	env.ProtocolMinor = 0
	raw, err = sdkegress.MarshalEnvelope(env)
	if err != nil {
		t.Fatal(err)
	}
	if decodeDispatchFrame(raw, 1) == nil {
		t.Fatal("published legacy minor-1 response rejected")
	}
	if decodeDispatchFrame(raw, 2) != nil {
		t.Fatal("legacy omitted minor accepted for minor-2 route")
	}
}

func TestUpstreamStatusPublicErrorPresence(t *testing.T) {
	t.Parallel()

	status := uint32(407)
	perr := errorFramePipelineError(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE, &strawpb.ErrorFrame{
		Code: strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE, UpstreamStatus: &status,
		Fact: "upstream_proxy_authentication_failed",
	})
	response := pipelineErrorResponse("request-1", perr)
	if response.UpstreamStatus == nil || *response.UpstreamStatus != status {
		t.Fatalf("upstream status = %v", response.UpstreamStatus)
	}
	if response.Details["fact"] != "upstream_proxy_authentication_failed" {
		t.Fatalf("public error details = %v, want fact retained", response.Details)
	}
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	err = json.Unmarshal(raw, &payload)
	if err != nil {
		t.Fatal(err)
	}
	if payload["upstream_status"] != float64(status) {
		t.Fatalf("public error = %s", raw)
	}

	absent := pipelineErrorResponse("request-2", &PipelineError{Code: UpstreamProxyFailure})
	if absent.UpstreamStatus != nil {
		t.Fatal("absent upstream status became present")
	}
}

func TestErrorFrameTimeoutTypeRemainsPublic(t *testing.T) {
	t.Parallel()
	timeoutType := strawpb.TimeoutType_TIMEOUT_TYPE_CONNECT_TIMEOUT

	perr := errorFramePipelineError(strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED, &strawpb.ErrorFrame{
		Code: strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED, TimeoutType: &timeoutType,
	})
	if perr.TimeoutType != "connect_timeout" {
		t.Fatalf("timeout type = %q, want connect_timeout", perr.TimeoutType)
	}
}

func TestErrorFrameRetryInfoPreservesPresence(t *testing.T) {
	t.Parallel()

	withoutRetry := errorFramePipelineError(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, &strawpb.ErrorFrame{
		Code: strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET,
	})
	if withoutRetry.RetryAfterMs != 0 {
		t.Fatalf("retry_after_ms without RetryInfo = %d, want 0", withoutRetry.RetryAfterMs)
	}

	withRetry := errorFramePipelineError(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, &strawpb.ErrorFrame{
		Code:  strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET,
		Retry: &strawpb.RetryInfo{RetryAfterMs: 250},
	})
	if withRetry.RetryAfterMs != 250 {
		t.Fatalf("retry_after_ms = %d, want 250", withRetry.RetryAfterMs)
	}
}
