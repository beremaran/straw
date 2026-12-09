package egress

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorUpstreamConnectionPoolReusesExactKey(t *testing.T) {
	t.Parallel()

	var newConns atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConns.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{unitTestHost: loopbackIP(t, server.URL)},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			if host == unitTestHost {
				return nil, errors.New("pooled dialer used original hostname")
			}

			var d net.Dialer

			return d.DialContext(ctx, network, address)
		},
		Pool: UpstreamConnectionPoolOptions{
			Enabled:             true,
			MaxIdleConnsPerHost: 2,
			IdleTimeout:         time.Second,
			MaxLifetime:         time.Minute,
		},
	})

	for range 2 {
		frames := exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
		if terminalErrorOrNil(frames) != nil {
			t.Fatalf("ExecuteWithDeployment() frames = %#v, want success", frames)
		}
	}
	if got := newConns.Load(); got != 1 {
		t.Fatalf("new connections = %d, want one reused connection", got)
	}

	frames := exec.ExecuteWithDeployment(context.Background(), "ten_b", requestStart(target, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("ExecuteWithDeployment() tenant b frames = %#v, want success", frames)
	}
	if got := newConns.Load(); got != 2 {
		t.Fatalf("new connections after tenant change = %d, want 2", got)
	}

	otherHostTarget := rewriteHost(t, server.URL, "other.test")
	exec.resolver = hostResolver{
		unitTestHost: loopbackIP(t, server.URL),
		"other.test": loopbackIP(t, server.URL),
	}
	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(otherHostTarget, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("ExecuteWithDeployment() other host frames = %#v, want success", frames)
	}
	if got := newConns.Load(); got != 3 {
		t.Fatalf("new connections after host change = %d, want 3", got)
	}

	start := requestStart(target, directPolicy(true))
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: "not_registered"}
	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, start, nil, 1, nil)
	if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT {
		t.Fatalf("code = %v, want unsupported_fingerprint", got)
	}
	if got := newConns.Load(); got != 3 {
		t.Fatalf("new connections after unsupported fingerprint = %d, want 3", got)
	}
}

func TestExecutorUpstreamConnectionPoolValidatesBeforeReuse(t *testing.T) {
	t.Parallel()

	var newConns atomic.Int32
	var closedConns atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		switch state {
		case http.StateNew:
			newConns.Add(1)
		case http.StateClosed:
			closedConns.Add(1)
		case http.StateActive, http.StateIdle, http.StateHijacked:
		default:
		}
	}
	server.Start()
	t.Cleanup(server.Close)

	resolver := &sequenceResolver{
		host: unitTestHost,
		ips: []netip.Addr{
			loopbackIP(t, server.URL),
			netip.MustParseAddr("203.0.113.77"),
		},
	}
	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{
		Resolver: resolver,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			if host == "203.0.113.77" {
				return nil, syscall.ECONNREFUSED
			}

			var d net.Dialer

			return d.DialContext(ctx, network, address)
		},
		Pool: UpstreamConnectionPoolOptions{
			Enabled:             true,
			MaxIdleConnsPerHost: 2,
			IdleTimeout:         time.Second,
			MaxLifetime:         time.Minute,
		},
	})

	frames := exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("first ExecuteWithDeployment() frames = %#v, want success", frames)
	}

	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, &strawpb.DestinationPolicy{
		AllowedCidrs:   []string{"203.0.113.77/32"},
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL,
	}), nil, 1, nil)
	if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED {
		t.Fatalf("code = %v, want fresh dial failure after stale pooled IP rejected", got)
	}
	if got := newConns.Load(); got != 1 {
		t.Fatalf("new connections = %d, want stale pooled connection not reused", got)
	}
	if got := resolver.lookups.Load(); got != 2 {
		t.Fatalf("DNS lookups = %d, want validation before each request", got)
	}
	deadline := time.Now().Add(time.Second)
	for closedConns.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if closedConns.Load() == 0 {
		t.Fatal("stale pooled connection was not closed after DNS rebinding")
	}
}
