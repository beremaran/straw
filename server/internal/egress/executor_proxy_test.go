package egress

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

func TestExecutorRoutesThroughValidatedTLSProxyEndpoint(t *testing.T) {
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("tls-proxy-endpoint"))
	}))
	defer destination.Close()
	proxy, observations := startForwardingConnectProxy(t, destination.Listener.Addr().String(), true)
	defer proxy.Close()
	roots := x509.NewCertPool()
	roots.AddCert(proxy.Certificate())
	executor := newProxyExecutor(t, proxy.URL, &countingResolver{}, ExecutorOptions{RootCAs: roots})

	frames := executor.Execute(context.Background(), remoteRequestStart(rewriteHost(t, destination.URL, "remote.test")), nil, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("TLS proxy endpoint request error = %#v", errFrame)
	}
	if len(observations) != 1 {
		t.Fatalf("CONNECT count = %d, want 1", len(observations))
	}
}

func TestExecutorRoutesBaselineHTTPThroughUpstreamProxy(t *testing.T) {
	var destinationProxyAuthorization string
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationProxyAuthorization = r.Header.Get("Proxy-Authorization")
		_, _ = w.Write([]byte("through-proxy"))
	}))
	defer destination.Close()

	proxy, observations := startForwardingConnectProxy(t, destination.Listener.Addr().String(), false)
	defer proxy.Close()
	resolver := &countingResolver{}
	executor := newProxyExecutor(t, proxy.URL, resolver, ExecutorOptions{
		Pool: UpstreamConnectionPoolOptions{Enabled: true},
	})
	start := remoteRequestStart(rewriteHost(t, destination.URL, "remote.test"))

	frames := executor.Execute(context.Background(), start, nil, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("Execute() error = %#v", errFrame)
	}
	if got := frames[0].GetOutboundStart().GetUpstreamProxyId(); got != testUpstreamProxyID {
		t.Fatalf("outbound upstream proxy id = %q, want %q", got, testUpstreamProxyID)
	}
	if got := string(frames[2].GetData().GetData()); got != "through-proxy" {
		t.Fatalf("response body = %q, want through-proxy", got)
	}
	if destinationProxyAuthorization != "" {
		t.Fatalf("destination received Proxy-Authorization %q", destinationProxyAuthorization)
	}
	if resolver.lookups.Load() != 0 {
		t.Fatalf("remote hostname resolver lookups = %d, want 0", resolver.lookups.Load())
	}

	observation := <-observations
	wantAuthority := authorityFromURL(t, start.GetUrl())
	wantAuthorization := "Basic " + base64.StdEncoding.EncodeToString([]byte("account-country-au-session-0123456789abcdef0123456789abcdef:secret"))
	if observation.authority != wantAuthority || observation.authorization != wantAuthorization {
		t.Fatalf("proxy observation = %+v, want authority %q and generated auth", observation, wantAuthority)
	}
}

func TestExecutorRoutesHTTP2AndNamedUTLSThroughUpstreamProxy(t *testing.T) {
	destination := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(xProtoHeader, r.Proto)
		_, _ = w.Write([]byte("tls-proxy"))
	}))
	destination.EnableHTTP2 = true
	destination.StartTLS()
	defer destination.Close()

	proxy, observations := startForwardingConnectProxy(t, destination.Listener.Addr().String(), false)
	defer proxy.Close()
	roots := x509.NewCertPool()
	roots.AddCert(destination.Certificate())
	executor := newProxyExecutor(t, proxy.URL, &countingResolver{}, ExecutorOptions{HTTP2Enabled: true, RootCAs: roots})
	targetURL := rewriteHost(t, destination.URL, "example.com")

	baseline := remoteRequestStart(targetURL)
	frames := executor.Execute(context.Background(), baseline, nil, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("HTTP/2 proxy request error = %#v", errFrame)
	}
	if got := responseHeaderValue(frames[1].GetResponseStart(), xProtoHeader); got != httpProtocol20 {
		t.Fatalf("baseline target protocol = %q, want HTTP/2.0", got)
	}

	profiled := remoteRequestStart(targetURL)
	profiled.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}
	frames = executor.Execute(context.Background(), profiled, nil, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("named uTLS proxy request error = %#v", errFrame)
	}
	if got := frames[0].GetOutboundStart().GetExecutedFingerprintProfile(); got != chrome120FingerprintProfile {
		t.Fatalf("executed fingerprint = %q, want %q", got, chrome120FingerprintProfile)
	}
	if len(observations) != 2 {
		t.Fatalf("CONNECT count = %d, want 2", len(observations))
	}
}

func TestExecutorRemoteRequestsBypassPoolAndOpenSeparateCONNECTs(t *testing.T) {
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer destination.Close()
	proxy, observations := startForwardingConnectProxy(t, destination.Listener.Addr().String(), false)
	defer proxy.Close()

	executor := newProxyExecutor(t, proxy.URL, &countingResolver{}, ExecutorOptions{
		Pool: UpstreamConnectionPoolOptions{Enabled: true, MaxIdleConnsPerHost: 2, IdleTimeout: time.Minute, MaxLifetime: time.Minute},
	})
	start := remoteRequestStart(rewriteHost(t, destination.URL, "sticky.test"))
	for range 2 {
		if errFrame := terminalErrorOrNil(executor.Execute(context.Background(), start, nil, 1, nil)); errFrame != nil {
			t.Fatalf("Execute() error = %#v", errFrame)
		}
	}
	if len(observations) != 2 {
		t.Fatalf("CONNECT count = %d, want one per request", len(observations))
	}
	if len(executor.pool.transports) != 0 {
		t.Fatalf("application pool transports = %d, want no proxy transports", len(executor.pool.transports))
	}
}

func TestExecutorRoutesRawTunnelThroughUpstreamProxy(t *testing.T) {
	destination, closeDestination := startEchoServer(t)
	defer closeDestination()
	proxy, observations := startForwardingConnectProxy(t, destination, false)
	defer proxy.Close()
	port := portFromAddress(t, destination)
	executor := newProxyExecutor(t, proxy.URL, &countingResolver{}, ExecutorOptions{})
	start := remoteTunnelStart("connect://opaque.test:" + port)

	conn, target, failure := (tunnelAdapter{executor: executor}).OpenTunnel(context.Background(), start)
	if failure != nil {
		t.Fatalf("OpenTunnel() failure = %#v", failure)
	}
	defer func() { _ = conn.Close() }()
	if target.Host != "opaque.test" || target.UpstreamProxyID != testUpstreamProxyID {
		t.Fatalf("raw target = %+v", target)
	}
	_, err := conn.Write([]byte("opaque"))
	if err != nil {
		t.Fatalf("raw tunnel write: %v", err)
	}

	buffer := make([]byte, len("opaque"))
	_, err = io.ReadFull(conn, buffer)
	if err != nil {
		t.Fatalf("raw tunnel read: %v", err)
	}
	if string(buffer) != "opaque" {
		t.Fatalf("raw tunnel bytes = %q, want opaque", buffer)
	}
	if len(observations) != 1 {
		t.Fatalf("CONNECT count = %d, want 1", len(observations))
	}
}

func TestExecutorRejectsRemoteLiteralBeforeProxyDial(t *testing.T) {
	var dials atomic.Int32
	profiles := resolveTestProfiles(t, "http://proxy.invalid:8080", false)
	executor := NewExecutor(ExecutorOptions{
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			dials.Add(1)

			return nil, errors.New("unexpected dial")
		},
		UpstreamProxyProfiles: profiles,
		UpstreamProxyPools:    map[string]string{testUpstreamProxyPool: testUpstreamProxyID},
	})
	start := remoteRequestStart("http://169.254.169.254/latest/meta-data")

	frames := executor.Execute(context.Background(), start, nil, 1, nil)
	if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("error code = %v, want destination_denied", got)
	}
	if dials.Load() != 0 {
		t.Fatalf("proxy dials = %d, want 0", dials.Load())
	}
	if frames[0].GetOutboundStart() != nil {
		t.Fatal("denied literal emitted OutboundStart")
	}
}

func TestExecutorRejectsPoolInstructionProfileMismatchesWithoutDial(t *testing.T) {
	profiles := resolveTestProfiles(t, "http://proxy.invalid:8080", false)
	tests := map[string]struct {
		pools    map[string]string
		profiles map[string]upstreamproxy.Profile
		start    *strawpb.RequestStart
	}{
		"proxy-pool-direct-mode": {
			pools:    map[string]string{testUpstreamProxyPool: testUpstreamProxyID},
			profiles: profiles,
			start: func() *strawpb.RequestStart {
				start := requestStart("http://unit.test", directPolicy(false))
				start.SelectedPoolId = testUpstreamProxyPool

				return start
			}(),
		},
		"remote-unbound-pool": {
			profiles: profiles,
			start:    remoteRequestStart("http://unit.test"),
		},
		"instruction-mismatch": {
			pools:    map[string]string{testUpstreamProxyPool: testUpstreamProxyID},
			profiles: profiles,
			start: func() *strawpb.RequestStart {
				start := remoteRequestStart("http://unit.test")
				start.UpstreamProxy.UpstreamProxyId = "other-profile"

				return start
			}(),
		},
		"missing-local-profile": {
			pools: map[string]string{testUpstreamProxyPool: testUpstreamProxyID},
			start: remoteRequestStart("http://unit.test"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var dials atomic.Int32
			executor := NewExecutor(ExecutorOptions{
				DialContext: func(context.Context, string, string) (net.Conn, error) {
					dials.Add(1)

					return nil, errors.New("unexpected dial")
				},
				UpstreamProxyProfiles: test.profiles,
				UpstreamProxyPools:    test.pools,
			})

			frames := executor.Execute(context.Background(), test.start, nil, 1, nil)
			failure := terminalError(t, frames)
			if failure.GetCode() != strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR || failure.GetFact() != upstreamProxyInstructionInvalidFact {
				t.Fatalf("failure = %#v, want instruction-invalid executor error", failure)
			}
			if dials.Load() != 0 {
				t.Fatalf("dials = %d, want 0", dials.Load())
			}
			if frames[0].GetOutboundStart() != nil {
				t.Fatal("binding mismatch emitted OutboundStart")
			}
		})
	}
}

func TestExecutorEmitsUpstreamStatusAndDirectProxyIDIsEmpty(t *testing.T) {
	endpoint, _, closeProxy := startStaticResponseProxy(t, "HTTP/1.1 407 Proxy Authentication Required\r\n\r\n")
	defer closeProxy()
	executor := newProxyExecutor(t, endpoint, &countingResolver{}, ExecutorOptions{})
	frames := executor.Execute(context.Background(), remoteRequestStart("http://remote.test"), nil, 1, nil)
	failure := terminalError(t, frames)
	if failure.UpstreamStatus == nil || failure.GetUpstreamStatus() != 407 {
		t.Fatalf("upstream status = %v, want present 407", failure.UpstreamStatus)
	}

	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer destination.Close()
	direct := NewExecutor(ExecutorOptions{Resolver: staticResolver{"direct.test": loopbackIP(t, destination.URL)}})
	directFrames := direct.Execute(context.Background(), requestStart(rewriteHost(t, destination.URL, "direct.test"), directPolicy(true)), nil, 1, nil)
	if errFrame := terminalErrorOrNil(directFrames); errFrame != nil {
		t.Fatalf("direct request error = %#v", errFrame)
	}
	if got := directFrames[0].GetOutboundStart().GetUpstreamProxyId(); got != "" {
		t.Fatalf("direct outbound proxy id = %q, want empty", got)
	}
}
