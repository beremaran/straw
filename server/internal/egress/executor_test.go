package egress

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorEmitsSuccessfulHTTPFramesAndAppliesInjection(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Set") != "two" {
			t.Fatalf("X-Set = %q, want two", r.Header.Get("X-Set"))
		}
		if got := r.Header.Values("X-Append"); strings.Join(got, ",") != "one,two" {
			t.Fatalf("X-Append = %q, want one,two", got)
		}
		if r.Header.Get("X-Remove") != "" {
			t.Fatalf("X-Remove = %q, want empty", r.Header.Get("X-Remove"))
		}
		if r.Header.Get("Cookie") != "session=abc" {
			t.Fatalf("Cookie = %q, want session=abc", r.Header.Get("Cookie"))
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if string(body) != "payload" {
			t.Fatalf("body = %q, want payload", body)
		}

		w.Header().Set("X-Origin", "ok")
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{unitTestHost: loopbackIP(t, server.URL)}})
	frames := exec.Execute(context.Background(), requestStart(target, directPolicy(true)), []byte("payload"), 3, nil)

	if len(frames) != 4 {
		t.Fatalf("len(frames) = %d, want 4", len(frames))
	}
	if got := frames[0].GetOutboundStart(); got == nil || got.GetTargetHost() != unitTestHost || got.GetAttempt() != 3 {
		t.Fatalf("outbound start = %#v", got)
	}
	if got := frames[1].GetResponseStart(); got == nil || got.GetStatus() != http.StatusTeapot {
		t.Fatalf("response start = %#v", got)
	}
	if got := string(frames[2].GetData().GetData()); got != "ok" {
		t.Fatalf("data = %q, want ok", got)
	}
	if got := frames[3].GetEnd(); got == nil || !got.GetSuccess() {
		t.Fatalf("end = %#v", got)
	}
}

func TestExecutorBaselineRegressionMatrixPreservesOriginStatuses(t *testing.T) {
	t.Parallel()

	for _, status := range []int{http.StatusOK, http.StatusMultipleChoices, http.StatusBadRequest, http.StatusInternalServerError} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte("baseline"))
			}))
			t.Cleanup(server.Close)

			target := rewriteHost(t, server.URL, "baseline.test")
			exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{"baseline.test": loopbackIP(t, server.URL)}})
			start := requestStart(target, directPolicy(true))
			frames := exec.Execute(context.Background(), start, nil, 1, nil)
			if errFrame := terminalErrorOrNil(frames); errFrame != nil {
				t.Fatalf("baseline status %d error = %#v", status, errFrame)
			}
			if got := int(frames[1].GetResponseStart().GetStatus()); got != status {
				t.Fatalf("status = %d, want %d", got, status)
			}
			if got := frames[0].GetOutboundStart().GetExecutedFingerprintProfile(); got != baselineFingerprintProfile {
				t.Fatalf("executed profile = %q, want baseline", got)
			}
		})
	}
}

// TestExecutorSendsOutboundStartBeforeConnect verifies the docs/public/architecture.md
// step 19 ordering that docs/public/architecture.md depends on: with a send callback the
// OutboundStartFrame is delivered before the upstream request is made, and is
// excluded from the returned batch.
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
	if last := frames[0].GetEnd(); last == nil || !last.GetSuccess() {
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

func TestExecutorStreamsResponseFramesBeforeUpstreamCompletes(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	firstData := make(chan struct{})
	body := bytes.Repeat([]byte("x"), responseFrameDataBytes+1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
		w.(http.Flusher).Flush()
		<-release
	}))
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{unitTestHost: loopbackIP(t, server.URL)}})
	done := make(chan []*strawpb.StreamFrame, 1)

	go func() {
		done <- exec.Execute(context.Background(), requestStart(target, directPolicy(true)), nil, 1, func(frame *strawpb.StreamFrame) {
			if frame.GetData() != nil {
				select {
				case <-firstData:
				default:
					close(firstData)
				}
			}
		})
	}()

	select {
	case <-firstData:
	case <-time.After(time.Second):
		t.Fatal("executor did not send response data before upstream handler completed")
	}

	close(release)

	frames := <-done
	if len(frames) != 1 || frames[0].GetEnd() == nil {
		t.Fatalf("returned frames = %#v, want terminal EndFrame only", frames)
	}
}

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
	start.DeadlineUnixMs = time.Now().Add(20 * time.Millisecond).UnixMilli()
	exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{"slow.test": loopbackIP(t, server.URL)}})

	errFrame := terminalError(t, exec.Execute(context.Background(), start, nil, 1, nil))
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

func TestP0TransportDefaults(t *testing.T) {
	t.Parallel()

	tr := NewP0Transport(func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("unused") })
	if !tr.DisableKeepAlives {
		t.Fatal("DisableKeepAlives = false, want true")
	}
	if tr.ForceAttemptHTTP2 {
		t.Fatal("ForceAttemptHTTP2 = true, want false")
	}
	if len(tr.TLSNextProto) != 0 {
		t.Fatalf("TLSNextProto len = %d, want 0", len(tr.TLSNextProto))
	}
}
