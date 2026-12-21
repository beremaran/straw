package egress

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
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
	if got := frames[0].GetOutboundStart(); got == nil || got.GetTargetHost() != unitTestHost {
		t.Fatalf("outbound start = %#v", got)
	}
	if got := frames[1].GetResponseStart(); got == nil || got.GetStatus() != http.StatusTeapot {
		t.Fatalf("response start = %#v", got)
	}
	if got := string(frames[2].GetData().GetData()); got != "ok" {
		t.Fatalf("data = %q, want ok", got)
	}
	if got := frames[3].GetEnd(); got == nil {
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

func TestExecutorStreamsResponseFramesBeforeUpstreamCompletes(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	firstData := make(chan struct{})
	body := bytes.Repeat([]byte("x"), egressproto.ResponseFrameDataBytes+1)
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
