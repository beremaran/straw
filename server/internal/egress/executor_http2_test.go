package egress

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/http2"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorHTTP2Negotiation(t *testing.T) {
	t.Parallel()

	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(xProtoHeader, r.Proto)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello"))
	}))
	ts.EnableHTTP2 = true
	ts.StartTLS()
	t.Cleanup(ts.Close)

	certPool := x509.NewCertPool()
	certPool.AddCert(ts.Certificate())

	target := rewriteHost(t, ts.URL, "http2.test")
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{"http2.test": loopbackIP(t, ts.URL)},
		HTTP2Enabled:       true,
		RootCAs:            certPool,
		InsecureSkipVerify: true,
	})

	frames := exec.Execute(context.Background(), requestStart(target, directPolicy(true)), nil, 1, nil)
	if len(frames) < 3 {
		t.Fatalf("len(frames) = %d, want at least 3", len(frames))
	}
	respStart := frames[1].GetResponseStart()
	if respStart == nil {
		t.Fatalf("expected response start frame, got nil")
	}

	proto := ""
	for _, h := range respStart.GetHeaders() {
		if h.GetName() == xProtoHeader {
			proto = string(h.GetValue())
		}
	}
	if proto != httpProtocol20 {
		t.Fatalf("expected HTTP/2.0, got %q", proto)
	}
}

func TestExecutorHTTP2FallbackToHTTP11(t *testing.T) {
	t.Parallel()

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(xProtoHeader, r.Proto)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello"))
	}))
	t.Cleanup(ts.Close)

	certPool := x509.NewCertPool()
	certPool.AddCert(ts.Certificate())

	target := rewriteHost(t, ts.URL, "fallback.test")
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{"fallback.test": loopbackIP(t, ts.URL)},
		HTTP2Enabled:       true,
		FallbackCacheTTL:   5 * time.Minute,
		RootCAs:            certPool,
		InsecureSkipVerify: true,
	})

	frames := exec.Execute(context.Background(), requestStart(target, directPolicy(true)), nil, 1, nil)
	if len(frames) < 3 {
		t.Fatalf("len(frames) = %d, want at least 3", len(frames))
	}
	respStart := frames[1].GetResponseStart()
	if respStart == nil {
		t.Fatalf("expected response start frame, got nil")
	}

	proto := ""
	for _, h := range respStart.GetHeaders() {
		if h.GetName() == xProtoHeader {
			proto = string(h.GetValue())
		}
	}
	if proto != httpProtocol11 {
		t.Fatalf("expected HTTP/1.1, got %q", proto)
	}

	if !exec.isHTTP11Only("fallback.test") {
		t.Fatalf("expected fallback.test to be cached as HTTP/1.1-only")
	}
}

func TestNewExecutorUsesConfiguredPoolAndFallbackCacheValues(t *testing.T) {
	t.Parallel()

	exec := NewExecutor(ExecutorOptions{
		FallbackCacheTTL: 17 * time.Second,
		Pool: UpstreamConnectionPoolOptions{
			Enabled:             true,
			MaxIdleConnsPerHost: 8,
			IdleTimeout:         30 * time.Second,
			MaxLifetime:         5 * time.Minute,
		},
	})
	if exec.fallbackCacheTTL != 17*time.Second {
		t.Fatalf("fallback cache TTL = %s, want 17s", exec.fallbackCacheTTL)
	}
	if exec.pool.maxIdle != 8 || exec.pool.idleTimeout != 30*time.Second || exec.pool.maxLifetime != 5*time.Minute {
		t.Fatalf("pool = %+v, want configured values", exec.pool)
	}
}

func TestExecutorHTTP11FallbackCacheEvictsOldHosts(t *testing.T) {
	t.Parallel()

	exec := NewExecutor(ExecutorOptions{FallbackCacheTTL: time.Hour})
	for i := 0; i <= maxHTTP11FallbackCacheEntries; i++ {
		exec.cacheHTTP11Only("fallback-" + strconv.Itoa(i))
	}

	if exec.isHTTP11Only("fallback-0") {
		t.Fatal("oldest fallback host remained cached after the cache limit was exceeded")
	}
	if !exec.isHTTP11Only("fallback-" + strconv.Itoa(maxHTTP11FallbackCacheEntries)) {
		t.Fatal("newest fallback host was not cached")
	}
}

func TestExecutorHTTP11FallbackCacheExpiresHosts(t *testing.T) {
	t.Parallel()

	now := time.Now()
	exec := NewExecutor(ExecutorOptions{
		FallbackCacheTTL: time.Minute,
		Now:              func() time.Time { return now },
	})
	exec.cacheHTTP11Only("fallback.test")

	if !exec.isHTTP11Only("fallback.test") {
		t.Fatal("host was not cached before its fallback TTL elapsed")
	}

	now = now.Add(2 * time.Minute)
	if exec.isHTTP11Only("fallback.test") {
		t.Fatal("host remained cached after its fallback TTL elapsed")
	}
}

func TestExecutorHTTP2HTTP11RequiredRetry(t *testing.T) {
	t.Parallel()

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(xProtoHeader, r.Proto)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("retry-ok"))
	}))
	t.Cleanup(ts.Close)

	certPool := x509.NewCertPool()
	certPool.AddCert(ts.Certificate())

	target := rewriteHost(t, ts.URL, "retry.test")

	var attempts atomic.Int32
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{"retry.test": loopbackIP(t, ts.URL)},
		HTTP2Enabled:       true,
		RootCAs:            certPool,
		InsecureSkipVerify: true,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			attempt := attempts.Add(1)
			if attempt == 1 {
				return nil, http2.StreamError{
					StreamID: 1,
					Code:     http2.ErrCodeHTTP11Required,
				}
			}

			return (&net.Dialer{}).DialContext(ctx, network, address)
		},
	})

	policy := directPolicy(true)
	reqStart := requestStart(target, policy)
	reqStart.Replayable = true

	frames := exec.Execute(context.Background(), reqStart, nil, 1, nil)
	if len(frames) < 3 {
		t.Fatalf("len(frames) = %d, want at least 3", len(frames))
	}
	respStart := frames[1].GetResponseStart()
	if respStart == nil {
		t.Fatalf("expected response start frame, got nil")
	}

	proto := ""
	for _, h := range respStart.GetHeaders() {
		if h.GetName() == xProtoHeader {
			proto = string(h.GetValue())
		}
	}
	if proto != httpProtocol11 {
		t.Fatalf("expected HTTP/1.1 on second attempt, got %q", proto)
	}

	if attempts.Load() != 2 {
		t.Fatalf("expected 2 dial attempts, got %d", attempts.Load())
	}
}

func TestExecutorHTTP2HTTP11RequiredNotReplayable(t *testing.T) {
	t.Parallel()

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(ts.Close)

	certPool := x509.NewCertPool()
	certPool.AddCert(ts.Certificate())

	target := rewriteHost(t, ts.URL, "noreplay.test")

	var attempts atomic.Int32
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{"noreplay.test": loopbackIP(t, ts.URL)},
		HTTP2Enabled:       true,
		RootCAs:            certPool,
		InsecureSkipVerify: true,
		DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
			attempts.Add(1)

			return nil, http2.StreamError{
				StreamID: 1,
				Code:     http2.ErrCodeHTTP11Required,
			}
		},
	})

	policy := directPolicy(true)
	reqStart := requestStart(target, policy)
	reqStart.Replayable = false

	frames := exec.Execute(context.Background(), reqStart, nil, 1, nil)
	errFrame := terminalError(t, frames)
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET || errFrame.GetDetails()["fact"] != "http_1_1_required" {
		t.Fatalf("unexpected error frame: %+v", errFrame)
	}

	if attempts.Load() != 1 {
		t.Fatalf("expected 1 dial attempt, got %d", attempts.Load())
	}
}
