package egress

import (
	"context"
	"encoding/base64"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	testUpstreamProxyID       = "proxy-profile"
	testUpstreamProxyPool     = "proxy-pool"
	testUpstreamProxyUsername = "account"
	testUpstreamProxyEndpoint = "http://proxy.test:8080"
	testUpstreamProxyRegion   = "nsw"
	testUpstreamProxyIPType   = "residential"
	testUpstreamProxySession  = "0123456789abcdef0123456789abcdef"
)

func TestUpstreamProxyConnectorSendsCONNECTAndPreservesBufferedBytes(t *testing.T) {
	endpoint, requests, closeProxy := startStaticResponseProxy(t, "HTTP/1.1 200 Connection Established\r\nContent-Length: 0\r\n\r\nhello")
	defer closeProxy()
	profiles := resolveTestProfiles(t, endpoint, true)
	connector := newUpstreamProxyConnector(profiles, (&net.Dialer{}).DialContext, nil)
	instruction := testProxyInstruction()

	conn, failure := connector.Open(context.Background(), instruction, "destination.test", 8443)
	if failure != nil {
		t.Fatalf("Open() failure = %v", failure)
	}
	defer func() { _ = conn.Close() }()

	request := <-requests
	wantAuthorization := "Basic " + base64.StdEncoding.EncodeToString([]byte("account-country-au-session-0123456789abcdef0123456789abcdef:secret"))
	if request.authority != "destination.test:8443" || request.host != request.authority || request.authorization != wantAuthorization {
		t.Fatalf("CONNECT request = %+v, want authority/Host/auth for destination.test:8443", request)
	}

	buffer := make([]byte, 5)
	_, err := io.ReadFull(conn, buffer)
	if err != nil {
		t.Fatalf("read buffered tunnel bytes: %v", err)
	}
	if string(buffer) != "hello" {
		t.Fatalf("buffered bytes = %q, want hello", buffer)
	}
}

func TestUpstreamProxyConnectorMapsResponses(t *testing.T) {
	oversized := "HTTP/1.1 200 OK\r\nX-Oversized: " + strings.Repeat("x", upstreamProxyResponseHeaderBytes) + "\r\n\r\n"
	tests := map[string]struct {
		response string
		fact     string
		status   uint32
	}{
		"authentication": {response: "HTTP/1.1 407 Proxy Authentication Required\r\n\r\n", fact: upstreamProxyAuthenticationFact, status: 407},
		"rejected":       {response: "HTTP/1.1 502 Bad Gateway\r\n\r\n", fact: upstreamProxyConnectRejectedFact, status: 502},
		"status-line":    {response: "HTTP/1.1 two Bad\r\n\r\n", fact: upstreamProxyProtocolErrorFact},
		"bare-lf":        {response: "HTTP/1.1 200 OK\n\n", fact: upstreamProxyProtocolErrorFact},
		"folded":         {response: "HTTP/1.1 200 OK\r\nX-Test: value\r\n folded\r\n\r\n", fact: upstreamProxyProtocolErrorFact},
		"body":           {response: "HTTP/1.1 200 OK\r\nContent-Length: 1\r\n\r\nx", fact: upstreamProxyProtocolErrorFact},
		"transfer":       {response: "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n", fact: upstreamProxyProtocolErrorFact},
		"oversized":      {response: oversized, fact: upstreamProxyProtocolErrorFact},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			endpoint, _, closeProxy := startStaticResponseProxy(t, test.response)
			defer closeProxy()
			connector := newUpstreamProxyConnector(resolveTestProfiles(t, endpoint, false), (&net.Dialer{}).DialContext, nil)

			conn, failure := connector.Open(context.Background(), testProxyInstruction(), "destination.test", 443)
			if conn != nil {
				_ = conn.Close()
				t.Fatal("Open() returned a connection for a rejected response")
			}
			if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE || failure.fact != test.fact {
				t.Fatalf("Open() failure = %#v, want upstream_proxy_failure/%s", failure, test.fact)
			}
			if test.status == 0 && failure.upstreamStatus != nil {
				t.Fatalf("upstream status = %v, want absent", *failure.upstreamStatus)
			}
			if test.status != 0 && (failure.upstreamStatus == nil || *failure.upstreamStatus != test.status) {
				t.Fatalf("upstream status = %v, want %d", failure.upstreamStatus, test.status)
			}
		})
	}
}

func TestUpstreamProxyConnectorUsesStrictOuterTLS(t *testing.T) {
	proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	proxy.Config.ErrorLog = log.New(io.Discard, "", 0)
	proxy.StartTLS()
	defer proxy.Close()

	connector := newUpstreamProxyConnector(resolveTestProfiles(t, proxy.URL, false), (&net.Dialer{}).DialContext, nil)
	_, failure := connector.Open(context.Background(), testProxyInstruction(), "destination.test", 443)
	if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE || failure.fact != upstreamProxyTLSFailedFact {
		t.Fatalf("Open() failure = %#v, want strict outer TLS failure", failure)
	}
}
