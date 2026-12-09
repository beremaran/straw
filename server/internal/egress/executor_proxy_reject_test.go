package egress

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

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
