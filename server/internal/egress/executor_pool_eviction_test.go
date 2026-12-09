package egress

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorUpstreamConnectionPoolEviction(t *testing.T) {
	t.Parallel()

	goroutinesBefore := runtime.NumGoroutine()
	var newConns atomic.Int32
	var closedConns atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad-protocol":
			if h, ok := w.(http.Hijacker); ok {
				conn, rw, err := h.Hijack()
				if err == nil {
					_, _ = rw.WriteString("not http\r\n\r\n")
					_ = rw.Flush()
					_ = conn.Close()
				}
			}
		case "/short":
			w.Header().Set("Content-Length", "10")
			_, _ = w.Write([]byte("x"))
			if h, ok := w.(http.Hijacker); ok {
				conn, _, err := h.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
		default:
			_, _ = w.Write([]byte("ok"))
		}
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

	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{unitTestHost: loopbackIP(t, server.URL)},
		Pool: UpstreamConnectionPoolOptions{
			Enabled:             true,
			MaxIdleConnsPerHost: 2,
			IdleTimeout:         10 * time.Millisecond,
			MaxLifetime:         20 * time.Millisecond,
		},
	})

	frames := exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("first ExecuteWithDeployment() frames = %#v, want success", frames)
	}

	time.Sleep(40 * time.Millisecond)
	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("second ExecuteWithDeployment() frames = %#v, want success", frames)
	}
	if got := newConns.Load(); got < 2 {
		t.Fatalf("new connections = %d, want idle/lifetime eviction to force a fresh connection", got)
	}

	shortTarget := target + "/short"
	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(shortTarget, directPolicy(true)), nil, 1, nil)
	if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET {
		t.Fatalf("code = %v, want upstream_reset", got)
	}
	before := newConns.Load()
	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("after body error frames = %#v, want success", frames)
	}
	if got := newConns.Load(); got <= before {
		t.Fatalf("new connections after body error = %d, want fresh connection beyond %d", got, before)
	}

	badProtocolTarget := target + "/bad-protocol"
	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(badProtocolTarget, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) == nil {
		t.Fatalf("bad protocol frames = %#v, want error", frames)
	}
	before = newConns.Load()
	frames = exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("after protocol error frames = %#v, want success", frames)
	}
	if got := newConns.Load(); got <= before {
		t.Fatalf("new connections after protocol error = %d, want fresh connection beyond %d", got, before)
	}

	beforeClose := closedConns.Load()
	exec.CloseIdleConnections()
	deadline := time.Now().Add(time.Second)
	for closedConns.Load() <= beforeClose && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if closedConns.Load() <= beforeClose {
		t.Fatal("CloseIdleConnections did not close any pooled connection")
	}

	deadline = time.Now().Add(time.Second)
	for runtime.NumGoroutine() > goroutinesBefore+20 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > goroutinesBefore+20 {
		t.Fatalf("goroutines after pool cleanup = %d, want <= %d", got, goroutinesBefore+20)
	}
}

func TestExecutorUpstreamConnectionPoolTLSFailureIsNotReused(t *testing.T) {
	t.Parallel()

	var newConns atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("tls"))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConns.Add(1)
		}
	}
	server.StartTLS()
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{unitTestHost: loopbackIP(t, server.URL)},
		Pool: UpstreamConnectionPoolOptions{
			Enabled:             true,
			MaxIdleConnsPerHost: 2,
			IdleTimeout:         time.Second,
			MaxLifetime:         time.Minute,
		},
	})

	for range 2 {
		frames := exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
		if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE {
			t.Fatalf("code = %v, want upstream_tls_failure", got)
		}
	}
	if got := newConns.Load(); got != 2 {
		t.Fatalf("new connections = %d, want TLS-failed connection not reused", got)
	}
}
