package egress

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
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

func TestUpstreamProxyConnectorCancellationClosesSocket(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer func() { _ = listener.Close() }()
	requestRead := make(chan struct{})
	socketClosed := make(chan struct{})
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		reader := bufio.NewReader(conn)
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		close(requestRead)
		_, _ = reader.ReadByte()
		close(socketClosed)
	}()

	profiles := resolveTestProfiles(t, "http://"+listener.Addr().String(), false)
	connector := newUpstreamProxyConnector(profiles, (&net.Dialer{}).DialContext, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan *executionError, 1)
	go func() {
		_, failure := connector.Open(ctx, testProxyInstruction(), "destination.test", 443)
		done <- failure
	}()
	select {
	case <-requestRead:
	case <-time.After(time.Second):
		t.Fatal("proxy did not receive CONNECT request")
	}
	cancel()

	select {
	case failure := <-done:
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_CANCELLED {
			t.Fatalf("cancellation failure = %#v, want cancelled", failure)
		}
	case <-time.After(time.Second):
		t.Fatal("connector did not return after cancellation")
	}
	select {
	case <-socketClosed:
	case <-time.After(time.Second):
		t.Fatal("connector cancellation did not close proxy socket")
	}
}

func TestUpstreamProxyConnectorMapsDeadlineAndDialFailure(t *testing.T) {
	t.Run("deadline", func(t *testing.T) {
		client, server := net.Pipe()
		defer func() { _ = server.Close() }()
		requestRead := make(chan struct{})
		go func() {
			request, err := http.ReadRequest(bufio.NewReader(server))
			if err == nil {
				_ = request.Body.Close()
				close(requestRead)
			}
		}()

		connector := newUpstreamProxyConnector(resolveTestProfiles(t, testUpstreamProxyEndpoint, false), func(context.Context, string, string) (net.Conn, error) {
			return client, nil
		}, nil)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, failure := connector.Open(ctx, testProxyInstruction(), "destination.test", 443)
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED || failure.timeoutType != strawpb.TimeoutType_TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT {
			t.Fatalf("deadline failure = %#v, want total timeout", failure)
		}
		select {
		case <-requestRead:
		default:
			t.Fatal("proxy did not receive CONNECT before deadline")
		}
	})

	t.Run("dial", func(t *testing.T) {
		var address string
		connector := newUpstreamProxyConnector(resolveTestProfiles(t, "http://configured.proxy:3128", false), func(_ context.Context, _, got string) (net.Conn, error) {
			address = got

			return nil, errors.New("dial failed")
		}, nil)
		_, failure := connector.Open(context.Background(), testProxyInstruction(), "destination.test", 443)
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE || failure.fact != upstreamProxyConnectFailedFact {
			t.Fatalf("dial failure = %#v, want upstream proxy connect failure", failure)
		}
		if address != "configured.proxy:3128" {
			t.Fatalf("dial address = %q, want configured endpoint only", address)
		}
	})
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

type countingResolver struct {
	lookups atomic.Int32
}

func (r *countingResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	r.lookups.Add(1)

	return nil, errors.New("remote target must not be resolved locally")
}

func (r *countingResolver) LookupCNAME(context.Context, string) ([]string, error) {
	r.lookups.Add(1)

	return nil, errors.New("remote target CNAME must not be resolved locally")
}

type connectRequestObservation struct {
	authority     string
	host          string
	authorization string
}

func startStaticResponseProxy(t *testing.T, response string) (string, <-chan connectRequestObservation, func()) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	requests := make(chan connectRequestObservation, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		request, readErr := http.ReadRequest(bufio.NewReader(conn))
		if readErr != nil {
			return
		}
		requests <- connectRequestObservation{authority: request.RequestURI, host: request.Host, authorization: request.Header.Get("Proxy-Authorization")}
		_, _ = io.WriteString(conn, response)
	}()

	return "http://" + listener.Addr().String(), requests, func() { _ = listener.Close() }
}

func startForwardingConnectProxy(t *testing.T, destination string, useTLS bool) (*httptest.Server, chan connectRequestObservation) {
	t.Helper()
	observations := make(chan connectRequestObservation, 16)
	proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		observations <- connectRequestObservation{authority: request.RequestURI, host: request.Host, authorization: request.Header.Get("Proxy-Authorization")}
		upstream, err := (&net.Dialer{}).DialContext(request.Context(), "tcp", destination)
		if err != nil {
			http.Error(w, "connect failed", http.StatusBadGateway)

			return
		}
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			_ = upstream.Close()
			http.Error(w, "hijacking unavailable", http.StatusInternalServerError)

			return
		}
		client, buffered, err := hijacker.Hijack()
		if err != nil {
			_ = upstream.Close()

			return
		}

		_, err = buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
		if err != nil {
			_ = client.Close()
			_ = upstream.Close()

			return
		}

		err = buffered.Flush()
		if err != nil {
			_ = client.Close()
			_ = upstream.Close()

			return
		}
		go func() {
			_, _ = io.Copy(upstream, client)
			_ = upstream.Close()
		}()
		_, _ = io.Copy(client, upstream)
		_ = client.Close()
	}))
	proxy.Config.ErrorLog = log.New(io.Discard, "", 0)
	if useTLS {
		proxy.StartTLS()
	} else {
		proxy.Start()
	}

	return proxy, observations
}

func startEchoServer(t *testing.T) (string, func()) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = io.Copy(conn, conn)
	}()

	return listener.Addr().String(), func() { _ = listener.Close() }
}

func resolveTestProfiles(t *testing.T, endpoint string, basic bool) map[string]upstreamproxy.Profile {
	t.Helper()
	auth := upstreamproxy.AuthConfig{Type: upstreamproxy.AuthNone}
	if basic {
		t.Setenv("TEST_CONNECT_PROXY_USERNAME", testUpstreamProxyUsername)
		t.Setenv("TEST_CONNECT_PROXY_PASSWORD", "secret")
		auth = upstreamproxy.AuthConfig{
			Type:             upstreamproxy.AuthBasic,
			UsernameEnv:      "TEST_CONNECT_PROXY_USERNAME",
			PasswordEnv:      "TEST_CONNECT_PROXY_PASSWORD",
			UsernameTemplate: "{{.Username}}-country-{{lower .Country}}-session-{{.Session}}",
		}
	}
	profiles, err := upstreamproxy.Resolve([]upstreamproxy.Config{{ID: testUpstreamProxyID, Endpoint: endpoint, Auth: auth}}, upstreamproxy.Capabilities{})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	return profiles
}

func newProxyExecutor(t *testing.T, endpoint string, resolver Resolver, additional ExecutorOptions) *Executor {
	t.Helper()
	additional.Resolver = resolver
	additional.UpstreamProxyProfiles = resolveTestProfiles(t, endpoint, true)
	additional.UpstreamProxyPools = map[string]string{testUpstreamProxyPool: testUpstreamProxyID}

	return NewExecutor(additional)
}

func remoteRequestStart(rawURL string) *strawpb.RequestStart {
	start := requestStart(rawURL, remotePolicy())
	start.SelectedPoolId = testUpstreamProxyPool
	start.UpstreamProxy = testProxyInstruction()

	return start
}

func remoteTunnelStart(rawURL string) *strawpb.RequestStart {
	start := tunnelStart(rawURL, remotePolicy())
	start.SelectedPoolId = testUpstreamProxyPool
	start.UpstreamProxy = testProxyInstruction()

	return start
}

func remotePolicy() *strawpb.DestinationPolicy {
	return &strawpb.DestinationPolicy{
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE,
	}
}

func testProxyInstruction() *strawpb.UpstreamProxyInstruction {
	return &strawpb.UpstreamProxyInstruction{
		UpstreamProxyId:   testUpstreamProxyID,
		ProviderSessionId: testUpstreamProxySession,
		Country:           "AU",
		Region:            testUpstreamProxyRegion,
		IpType:            testUpstreamProxyIPType,
	}
}

func authorityFromURL(t *testing.T, rawURL string) string {
	t.Helper()
	target, failure := parseTarget(&strawpb.RequestStart{Url: rawURL})
	if failure != nil {
		t.Fatalf("parseTarget() failure = %v", failure)
	}

	return net.JoinHostPort(target.host, strconv.FormatUint(uint64(target.port), 10))
}

func responseHeaderValue(response *strawpb.ResponseStart, name string) string {
	for _, header := range response.GetHeaders() {
		if header.GetName() == name {
			return string(header.GetValue())
		}
	}

	return ""
}

func portFromAddress(t *testing.T, address string) string {
	t.Helper()
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("SplitHostPort(%q): %v", address, err)
	}

	return port
}
