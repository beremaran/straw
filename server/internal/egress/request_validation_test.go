package egress

import (
	"bytes"
	"context"
	"io"
	"reflect"
	"strings"
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

func TestOutboundRequestPreservesHeadersAndBody(t *testing.T) {
	start := &strawpb.RequestStart{
		Method: "POST",
		Url:    "https://example.test/path",
		Headers: []*strawpb.Header{
			{Name: "X-First", Value: []byte("first")},
			{Name: "X-Shared", Value: []byte("old")},
			{Name: "X-Last", Value: []byte("last")},
			{Name: "X-Repeat", Value: []byte("one")},
			{Name: "x-repeat", Value: []byte("two")},
		},
		InjectionOperations: []*strawpb.InjectionOperation{
			{Op: opAppend, HeaderName: "X-Second", Value: []byte("second")},
			{Op: opSet, HeaderName: "x-shared", Value: []byte("new")},
			{Op: opRemove, HeaderName: "X-Last"},
			{Op: opAppend, HeaderName: "X-Shared", Value: []byte("appended")},
			{Op: opSet, HeaderName: "X-New", Value: []byte("new header")},
		},
	}
	body := []byte("request body")

	ordinary, failure := buildOutboundRequest(context.Background(), start, body)
	if failure != nil {
		t.Fatalf("build ordinary request: %#v", failure)
	}
	profiled, failure := buildOutboundRequest(context.Background(), start, body)
	if failure != nil {
		t.Fatalf("build profiled request: %#v", failure)
	}

	if ordinary.request.Method != profiled.request.Method || ordinary.request.URL.String() != profiled.request.URL.String() {
		t.Fatalf("request target differs: ordinary %s %s, profiled %s %s", ordinary.request.Method, ordinary.request.URL, profiled.request.Method, profiled.request.URL)
	}
	if !reflect.DeepEqual(ordinary.request.Header, profiled.request.Header) {
		t.Fatalf("headers differ: ordinary %#v, profiled %#v", ordinary.request.Header, profiled.request.Header)
	}
	profiled.request.Close = true
	if ordinary.request.Close || !profiled.request.Close {
		t.Fatalf("Close = ordinary %t, profiled %t, want false and true", ordinary.request.Close, profiled.request.Close)
	}
	if got, want := profiled.headerOrder, []string{"x-first", "x-shared", "x-repeat", "x-second", "x-new"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("header order = %#v, want %#v", got, want)
	}
	if got, want := ordinary.request.Header.Values("X-Repeat"), []string{"one", "two"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("duplicate values = %#v, want %#v", got, want)
	}
	if got, want := ordinary.request.Header.Values("X-Shared"), []string{"new", "appended"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("injected values = %#v, want %#v", got, want)
	}
	if ordinary.request.Header.Get("X-Last") != "" {
		t.Fatalf("removed header remains: %#v", ordinary.request.Header.Values("X-Last"))
	}
	if ordinary.request.ContentLength != int64(len(body)) || profiled.request.ContentLength != int64(len(body)) {
		t.Fatalf("content lengths = %d and %d, want %d", ordinary.request.ContentLength, profiled.request.ContentLength, len(body))
	}

	var wire bytes.Buffer
	if err := writeProfiledHTTP1Request(&wire, profiled); err != nil {
		t.Fatalf("encode profiled request: %v", err)
	}
	wireBytes := wire.Bytes()
	_, profiledBody, hasBody := bytes.Cut(wireBytes, []byte("\r\n\r\n"))
	if !hasBody || !bytes.Equal(profiledBody, body) {
		t.Fatalf("profiled wire body = %q, want %q", profiledBody, body)
	}
	wantHeaderLines := []string{
		"X-First: first\r\n",
		"X-Shared: new\r\n",
		"X-Shared: appended\r\n",
		"X-Repeat: one\r\n",
		"X-Repeat: two\r\n",
		"X-Second: second\r\n",
		"X-New: new header\r\n",
	}
	wireText := string(wireBytes)
	previous := -1
	for _, line := range wantHeaderLines {
		index := strings.Index(wireText, line)
		if index <= previous {
			t.Fatalf("profiled wire headers do not preserve order at %q in %q", line, wireBytes)
		}
		previous = index
	}

	ordinaryBody, err := io.ReadAll(ordinary.request.Body)
	if err != nil {
		t.Fatalf("read ordinary body: %v", err)
	}
	if !bytes.Equal(ordinaryBody, body) {
		t.Fatalf("ordinary request body = %q, want %q", ordinaryBody, body)
	}
}

func TestOutboundRequestPreservesNilBody(t *testing.T) {
	start := &strawpb.RequestStart{Method: "GET", Url: "https://example.test/"}

	ordinary, failure := buildOutboundRequest(context.Background(), start, nil)
	if failure != nil {
		t.Fatalf("build ordinary request: %#v", failure)
	}
	profiled, failure := buildOutboundRequest(context.Background(), start, nil)
	if failure != nil {
		t.Fatalf("build profiled request: %#v", failure)
	}
	if ordinary.request.Body != nil || profiled.request.Body != nil {
		t.Fatalf("nil body became non-nil: ordinary %#v, profiled %#v", ordinary.request.Body, profiled.request.Body)
	}
}

func TestValidateStartKeepsTunnelSpecificRules(t *testing.T) {
	validTunnel := tunnelStart("http://example.test:443/", directPolicy(false))
	failure := validateStart(validTunnel, strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL)
	if failure != nil {
		t.Fatalf("validate tunnel start: %#v", failure)
	}

	profiledTunnel := tunnelStart("http://example.test:443/", directPolicy(false))
	profiledTunnel.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: "named-profile"}
	failure = validateStart(profiledTunnel, strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL)
	if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT {
		t.Fatalf("profiled tunnel failure = %#v, want unsupported fingerprint", failure)
	}

	headerTunnel := tunnelStart("http://example.test:443/", directPolicy(false))
	headerTunnel.Headers = []*strawpb.Header{{Name: "X-Tunnel-Header", Value: []byte("value")}}
	failure = validateStart(headerTunnel, strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL)
	if failure == nil || failure.fact != invalidRequestStartFact {
		t.Fatalf("header tunnel failure = %#v, want invalid request start", failure)
	}

	decoded := requestStart("http://example.test/", directPolicy(false))
	failure = validateStart(decoded, strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP)
	if failure != nil {
		t.Fatalf("validate decoded start: %#v", failure)
	}

	unsupportedDecoded := requestStart("http://example.test/", directPolicy(false))
	unsupportedDecoded.Method = "CONNECT"
	unsupportedDecoded.DestinationPolicy.ResolutionMode = strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED
	failure = validateStart(unsupportedDecoded, strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP)
	if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED || failure.fact != unsupportedModeFact {
		t.Fatalf("unsupported decoded mode failure = %#v, want destination denied", failure)
	}

	unspecifiedMode := validateStart(requestStart("http://example.test/", directPolicy(false)), strawpb.RequestMode_REQUEST_MODE_UNSPECIFIED)
	if unspecifiedMode == nil || unspecifiedMode.fact != invalidRequestStartFact {
		t.Fatalf("unspecified mode failure = %#v, want invalid request start", unspecifiedMode)
	}

	invalidTunnelMethod := tunnelStart("http://example.test:443/", directPolicy(false))
	invalidTunnelMethod.Method = "GET"
	invalidTunnelMethod.DestinationPolicy.ResolutionMode = strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED
	failure = validateStart(invalidTunnelMethod, strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL)
	if failure == nil || failure.fact != invalidRequestStartFact {
		t.Fatalf("invalid tunnel method failure = %#v, want invalid request start", failure)
	}
}

func TestSafeOutboundHeaderRejectsCanonicalDenySet(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"Host",
		"Content-Length",
		"Transfer-Encoding",
		"Connection",
		"Proxy-Authorization",
		"Keep-Alive",
		"Proxy-Authenticate",
		"Proxy-Connection",
		"Te",
		"Trailer",
		"Upgrade",
		"x-straw-route",
	} {
		if safeOutboundHeader(name, []byte("ok")) {
			t.Errorf("safeOutboundHeader(%q) = true, want false for a denied header", name)
		}
	}

	if !safeOutboundHeader("X-Ordinary", []byte("ok")) {
		t.Error("safeOutboundHeader(X-Ordinary) = false, want true for an unnominated header")
	}
}
