package egress

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"golang.org/x/net/http2"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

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
		insecureSkipVerify: true,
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
		insecureSkipVerify: true,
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
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET || errFrame.GetFact() != "http_1_1_required" {
		t.Fatalf("unexpected error frame: %+v", errFrame)
	}

	if attempts.Load() != 1 {
		t.Fatalf("expected 1 dial attempt, got %d", attempts.Load())
	}
}
