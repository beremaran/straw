package control

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestResolveRouteExecutionDirectAndProxy(t *testing.T) {
	t.Parallel()

	target, err := url.Parse("https://www.example.com/products")
	if err != nil {
		t.Fatal(err)
	}
	in := DispatchInput{
		Identity: Identity{},
		Request: &ValidatedRequest{
			Method: http.MethodGet,
			URL:    target,
			Routing: RoutingHints{
				Country: "AU", Region: testProxyRegion, IPType: routingIPType, StickySessionID: testStickySessionID,
			},
		},
	}
	dispatcher := NewDefaultRequestDispatcher(RequestDispatcherOptions{Workers: testRoutingCandidates{}})
	snapshot := config.NewSnapshot(1)
	prepared := prepareCachedSnapshot(snapshot)

	direct, perr := dispatcher.resolveRouteExecution(in, prepared, RouteOutcome{PoolID: "direct"}, false)
	if perr != nil {
		t.Fatalf("direct execution: %v", perr)
	}
	if direct.upstreamProxy != nil || direct.policy.Policy.GetResolutionMode() != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL {
		t.Fatalf("direct execution = %+v", direct)
	}

	route := RouteOutcome{
		PoolID: "proxy-pool", UpstreamProxyID: "provider-profile", TrustedRemoteResolution: true,
		StickySessionTTLSeconds: 900, ProtocolMinor: 2,
	}
	proxied, perr := dispatcher.resolveRouteExecution(in, prepared, route, false)
	if perr != nil {
		t.Fatalf("proxy execution: %v", perr)
	}
	if proxied.policy.Policy.GetResolutionMode() != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		t.Fatalf("resolution mode = %v", proxied.policy.Policy.GetResolutionMode())
	}
	instruction := proxied.upstreamProxy
	if instruction.GetUpstreamProxyId() != route.UpstreamProxyID || instruction.GetCountry() != "AU" || instruction.GetRegion() != testProxyRegion || instruction.GetIpType() != routingIPType {
		t.Fatalf("instruction = %+v", instruction)
	}
	wantSession := deriveProviderSessionID(route, "AU", testProxyRegion, routingIPType, testStickySessionID)
	if instruction.GetProviderSessionId() != wantSession || len(wantSession) != 32 {
		t.Fatalf("provider session = %q, want %q", instruction.GetProviderSessionId(), wantSession)
	}

	otherRoute := route
	otherRoute.PoolID = "other-pool"
	other, perr := dispatcher.resolveRouteExecution(in, prepared, otherRoute, true)
	if perr != nil {
		t.Fatalf("fallback execution: %v", perr)
	}
	if other.upstreamProxy.GetProviderSessionId() == instruction.GetProviderSessionId() {
		t.Fatal("different-pool fallback retained provider session")
	}
	if other.policy.FingerprintProfile != "" || len(other.policy.InjectionOperations) != 0 {
		t.Fatal("raw tunnel execution retained decoded HTTP policy")
	}
}

func TestMinor2RouteResponseFrameContract(t *testing.T) {
	t.Parallel()

	dispatcher := NewDefaultRequestDispatcher(RequestDispatcherOptions{Workers: testRoutingCandidates{}})
	route := RouteOutcome{WorkerID: "worker-1", UpstreamProxyID: "proxy-1", ProtocolMinor: 2}
	outbound, response := false, false

	if perr := dispatcher.validateRouteResponseFrame(route, responseStartTestFrame(), &outbound, &response); perr == nil || perr.Code != ProtocolError {
		t.Fatalf("response before outbound = %#v", perr)
	}

	outbound, response = false, false
	wrong := outboundStartTestFrame("wrong")
	if perr := dispatcher.validateRouteResponseFrame(route, wrong, &outbound, &response); perr == nil || perr.Code != ProtocolError {
		t.Fatalf("wrong proxy outbound = %#v", perr)
	}

	outbound, response = false, false
	if perr := dispatcher.validateRouteResponseFrame(route, outboundStartTestFrame("proxy-1"), &outbound, &response); perr != nil {
		t.Fatalf("matching outbound: %v", perr)
	}
	if perr := dispatcher.validateRouteResponseFrame(route, responseStartTestFrame(), &outbound, &response); perr != nil {
		t.Fatalf("response after outbound: %v", perr)
	}
	if perr := dispatcher.validateRouteResponseFrame(route, responseStartTestFrame(), &outbound, &response); perr == nil || perr.Code != ProtocolError {
		t.Fatalf("duplicate response start = %#v", perr)
	}
	if perr := dispatcher.validateRouteResponseFrame(route, outboundStartTestFrame("proxy-1"), &outbound, &response); perr == nil || perr.Code != ProtocolError {
		t.Fatalf("duplicate outbound = %#v", perr)
	}

	outbound, response = false, false
	errorFrame := &strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Error{Error: &strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR}}}
	if perr := dispatcher.validateRouteResponseFrame(route, errorFrame, &outbound, &response); perr != nil {
		t.Fatalf("terminal error before outbound: %v", perr)
	}
	endFrame := &strawpb.StreamFrame{Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}
	if perr := dispatcher.validateRouteResponseFrame(route, endFrame, &outbound, &response); perr == nil || perr.Code != ProtocolError {
		t.Fatalf("successful end before outbound = %#v", perr)
	}
	outbound = true
	if perr := dispatcher.validateRouteResponseFrame(route, endFrame, &outbound, &response); perr == nil || perr.Code != ProtocolError {
		t.Fatalf("successful end before response = %#v", perr)
	}
	response = true
	if perr := dispatcher.validateRouteResponseFrame(route, endFrame, &outbound, &response); perr != nil {
		t.Fatalf("successful end after response: %v", perr)
	}

	direct := RouteOutcome{ProtocolMinor: 2}
	outbound, response = false, false
	if perr := dispatcher.validateRouteResponseFrame(direct, outboundStartTestFrame(""), &outbound, &response); perr != nil {
		t.Fatalf("direct outbound: %v", perr)
	}
}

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

func outboundStartTestFrame(proxyID string) *strawpb.StreamFrame {
	return &strawpb.StreamFrame{Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{UpstreamProxyId: proxyID}}}
}

func responseStartTestFrame() *strawpb.StreamFrame {
	return &strawpb.StreamFrame{Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{Status: http.StatusOK}}}
}
