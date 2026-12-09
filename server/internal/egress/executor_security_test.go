package egress

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorRejectsUnsafeHeaderInjection(t *testing.T) {
	t.Parallel()

	tests := map[string]*strawpb.InjectionOperation{
		"host":               {Op: opSet, HeaderName: "Host", Value: []byte("evil.test")},
		"invalid name":       {Op: opSet, HeaderName: "X Bad", Value: []byte("value")},
		"crlf":               {Op: opAppend, HeaderName: "X-Test", Value: []byte("bad\r\nvalue")},
		"control byte value": {Op: opSet, HeaderName: "X-Test", Value: []byte{0}},
		"duplicate":          {Op: opSet, HeaderName: "X-Dupe", Value: []byte("one")},
	}
	for name, op := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			start := requestStart("http://header.test", directPolicy(true))
			start.InjectionOperations = []*strawpb.InjectionOperation{op}
			if name == "duplicate" {
				start.InjectionOperations = append(start.InjectionOperations, &strawpb.InjectionOperation{Op: opSet, HeaderName: "x-dupe", Value: []byte("two")})
			}
			exec := NewExecutor(ExecutorOptions{
				Resolver: staticResolver{"header.test": netip.MustParseAddr("127.0.0.1")},
				DialContext: func(context.Context, string, string) (net.Conn, error) {
					t.Fatal("executor dialed after unsafe injection")

					return nil, errors.New("unexpected dial")
				},
			})

			errFrame := terminalError(t, exec.Execute(context.Background(), start, nil, 1, nil))
			if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR {
				t.Fatalf("code = %v, want executor_internal_error", errFrame.GetCode())
			}
			if got := errFrame.GetFact(); got != "header_injection_failed" {
				t.Fatalf("fact = %q, want header_injection_failed", got)
			}
		})
	}
}

func TestExecutorEnforcesTotalDeadline(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(80 * time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, "slow.test")
	start := requestStart(target, directPolicy(true))
	exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{"slow.test": loopbackIP(t, server.URL)}})

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(20*time.Millisecond))
	defer cancel()
	errFrame := terminalError(t, exec.Execute(ctx, start, nil, 1, nil))
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED {
		t.Fatalf("code = %v, want timeout_exceeded", errFrame.GetCode())
	}
	if errFrame.GetTimeoutType() != strawpb.TimeoutType_TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT {
		t.Fatalf("timeout type = %v, want total deadline", errFrame.GetTimeoutType())
	}
}

func TestExecutorDoesNotFollowRedirects(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/next" {
			w.WriteHeader(http.StatusOK)

			return
		}
		http.Redirect(w, r, "/next", http.StatusFound)
	}))
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, "redirect.test")
	exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{"redirect.test": loopbackIP(t, server.URL)}})
	frames := exec.Execute(context.Background(), requestStart(target, directPolicy(true)), nil, 1, nil)

	if got := frames[1].GetResponseStart().GetStatus(); got != http.StatusFound {
		t.Fatalf("status = %d, want redirect passthrough %d", got, http.StatusFound)
	}
}
