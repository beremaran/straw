package egress

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorSendsOutboundStartBeforeConnect(t *testing.T) {
	t.Parallel()

	upstreamHit := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(upstreamHit)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	var sent []*strawpb.StreamFrame

	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{unitTestHost: loopbackIP(t, server.URL)}})
	frames := exec.Execute(context.Background(), requestStart(target, directPolicy(true)), nil, 1, func(frame *strawpb.StreamFrame) {
		if frame.GetOutboundStart() != nil {
			select {
			case <-upstreamHit:
				t.Error("OutboundStart sent after upstream was contacted")
			default:
			}
		}

		sent = append(sent, frame)
	})

	if len(sent) == 0 || sent[0].GetOutboundStart() == nil {
		t.Fatalf("sent = %#v, want first callback frame to be OutboundStart", sent)
	}
	for _, frame := range frames {
		if frame.GetOutboundStart() != nil {
			t.Fatalf("returned batch still contains OutboundStart: %#v", frame)
		}
	}
	if len(frames) != 1 {
		t.Fatalf("returned frames = %#v, want terminal frame only", frames)
	}
	if last := frames[0].GetEnd(); last == nil {
		t.Fatalf("terminal frame = %#v, want successful EndFrame", frames[len(frames)-1])
	}
}

func TestProfileConformanceEmitsExecutedAfterLocalResolutionBeforeDNS(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	resolver := &profileOrderResolver{addr: loopbackIP(t, server.URL)}
	exec := NewExecutor(ExecutorOptions{Resolver: resolver})
	start := requestStart(rewriteHost(t, server.URL, "ordered.profile.test"), directPolicy(true))
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	var sawOutbound bool
	frames := exec.Execute(context.Background(), start, nil, 1, func(frame *strawpb.StreamFrame) {
		if outbound := frame.GetOutboundStart(); outbound != nil {
			sawOutbound = true
			if got := outbound.GetExecutedFingerprintProfile(); got != chrome120FingerprintProfile {
				t.Errorf("executed fingerprint = %q, want %q", got, chrome120FingerprintProfile)
			}
			if got := resolver.lookups.Load(); got != 0 {
				t.Errorf("DNS lookups before OutboundStart = %d, want 0", got)
			}
		}
	})
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("profiled request error = %#v", errFrame)
	}
	if !sawOutbound {
		t.Fatal("missing OutboundStart frame")
	}
}

func TestExecutorRejectsUnknownFingerprintBeforeOutboundOrDNS(t *testing.T) {
	t.Parallel()

	resolver := &profileOrderResolver{addr: netip.MustParseAddr("127.0.0.1")}
	exec := NewExecutor(ExecutorOptions{Resolver: resolver})
	start := requestStart("http://unsupported.profile.test/", directPolicy(true))
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: "not_registered"}

	sawOutbound := false
	frames := exec.Execute(context.Background(), start, nil, 1, func(frame *strawpb.StreamFrame) {
		if frame.GetOutboundStart() != nil {
			sawOutbound = true
		}
	})
	if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT {
		t.Fatalf("error code = %v, want unsupported_fingerprint", got)
	}
	if sawOutbound {
		t.Fatal("unsupported profile emitted OutboundStart")
	}
	if got := resolver.lookups.Load(); got != 0 {
		t.Fatalf("DNS lookups = %d, want 0", got)
	}
}
