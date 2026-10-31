package control

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	responseStreamTestBody = "hello"
	decodedMode            = "decoded"
	rawMode                = "raw"
	tunnelMode             = "tunnel"
)

func TestResponseStreamSinksShareFrameLifecycle(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{decodedMode, rawMode, tunnelMode} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			dispatcher := NewDefaultRequestDispatcher(RequestDispatcherOptions{Now: time.Now, MaxInlineResponseBodyBytes: 1024})
			state := newResponseStreamState(dispatcher, RouteOutcome{}, time.Now().Add(time.Minute), "", DispatchInput{}, 1, nil)
			state.result.status = http.StatusOK
			var raw *httptest.ResponseRecorder
			var tunnel bytes.Buffer
			var decoded decodedResponseSink
			switch mode {
			case decodedMode:
				decoded = decodedResponseSink{dispatcher: dispatcher, result: &state.result}
				state.sink = &decoded
			case rawMode:
				raw = httptest.NewRecorder()
				state.sink = &rawResponseSink{w: raw}
			case tunnelMode:
				state.sink = &tunnelResponseSink{rw: &tunnel}
			}

			frames := make(chan *strawpb.StreamFrame, 4)
			for _, frame := range []*strawpb.StreamFrame{
				{StreamSeq: 1, Attempt: defaultRequestAttempt, Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{}}},
				{StreamSeq: 2, Attempt: defaultRequestAttempt, Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{Status: http.StatusOK}}},
				{StreamSeq: 3, Attempt: defaultRequestAttempt, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: 0, Data: []byte(responseStreamTestBody)}}},
				{StreamSeq: 4, Attempt: defaultRequestAttempt, Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{Success: true}}},
			} {
				frames <- frame
			}
			close(frames)

			committed, perr := state.run(context.Background(), frames)
			if perr != nil {
				t.Fatalf("stream error = %v", perr)
			}
			if committed != (mode != decodedMode) {
				t.Fatalf("committed = %v", committed)
			}
			if !state.outboundStarted || !state.responseStarted || state.result.size != 5 {
				t.Fatalf("stream state = %+v", state)
			}

			switch mode {
			case decodedMode:
				if string(state.result.body) != responseStreamTestBody {
					t.Fatalf("decoded body = %q", state.result.body)
				}
			case rawMode:
				if raw.Body.String() != responseStreamTestBody {
					t.Fatalf("raw body = %q", raw.Body.String())
				}
			case tunnelMode:
				if got, want := tunnel.String(), "HTTP/1.1 200 Connection Established\r\n\r\n"+responseStreamTestBody; got != want {
					t.Fatalf("tunnel bytes = %q", got)
				}
			}
		})
	}
}
