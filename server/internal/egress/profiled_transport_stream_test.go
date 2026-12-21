package egress

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/http2"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func TestProfileConformanceStreamsBodyAndLateTrailers(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	body := bytes.Repeat([]byte("x"), egressproto.ResponseFrameDataBytes+1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Add("Trailer", "X-Late")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		<-release
		w.Header().Set("X-Late", profiledLateTrailerValue)
	}))
	server.StartTLS()
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, "stream.profile.test")
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{"stream.profile.test": loopbackIP(t, server.URL)},
		insecureSkipVerify: true,
	})
	start := requestStart(target, directPolicy(true))
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	var (
		mu       sync.Mutex
		frames   []*strawpb.StreamFrame
		first    = make(chan struct{})
		firstOne sync.Once
		done     = make(chan struct{})
	)
	go func() {
		defer close(done)
		exec.Execute(context.Background(), start, nil, 1, func(frame *strawpb.StreamFrame) {
			mu.Lock()
			frames = append(frames, frame)
			mu.Unlock()
			if frame.GetData() != nil {
				firstOne.Do(func() { close(first) })
			}
		})
	}()

	select {
	case <-first:
	case <-time.After(2 * time.Second):
		t.Fatal("profiled transport did not stream the first body frame")
	}
	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("profiled transport did not finish after trailer release")
	}

	mu.Lock()
	defer mu.Unlock()
	dataFrames := 0
	trailerSeen := false
	for _, frame := range frames {
		if frame.GetData() != nil {
			dataFrames++
		}
		if trailer := frame.GetTrailers(); trailer != nil {
			trailerSeen = trailer.GetHeaders()[0].GetName() == "X-Late" && string(trailer.GetHeaders()[0].GetValue()) == profiledLateTrailerValue
		}
		if errFrame := frame.GetError(); errFrame != nil {
			t.Fatalf("profiled streaming error = %#v", errFrame)
		}
	}
	if dataFrames < 2 {
		t.Fatalf("data frames = %d, want at least 2 for 32 KiB streaming", dataFrames)
	}
	if !trailerSeen {
		t.Fatal("late response trailer was not emitted")
	}
}

func TestProfileConformanceUploadsMaximumInlineBodyWithFlowControl(t *testing.T) {
	t.Parallel()

	body := bytes.Repeat([]byte("p"), 1<<20)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}
		if !bytes.Equal(got, body) {
			http.Error(w, "body mismatch", http.StatusBadRequest)

			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, "upload.profile.test")
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{"upload.profile.test": loopbackIP(t, server.URL)},
		insecureSkipVerify: true,
	})
	start := requestStart(target, directPolicy(true))
	start.Method = http.MethodPost
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	frames := exec.Execute(context.Background(), start, body, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("profiled upload error = %#v", errFrame)
	}
	if got := frames[1].GetResponseStart().GetStatus(); got != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", got, http.StatusNoContent)
	}
}

func TestProfileErrorMappingUsesHTTP2StreamError(t *testing.T) {
	t.Parallel()

	failure, ok := mapHTTP2Error(http2.StreamError{Code: http2.ErrCodeRefusedStream})
	if !ok {
		t.Fatal("mapHTTP2Error() did not recognize http2.StreamError")
	}
	if failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET {
		t.Fatalf("mapped code = %v, want upstream_reset", failure.code)
	}
}
