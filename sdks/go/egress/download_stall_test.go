package egress

import (
	"context"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

// bodyStreamExecutor streams size bytes through send in chunk-sized frames,
// the way the real executor streams an upstream response body. chunk is well
// under responseFrameDataBytes because a real body.Read returns whatever the
// socket has, not a full frame.
type bodyStreamExecutor struct {
	size  int
	chunk int
}

func (e *bodyStreamExecutor) Execute(_ context.Context, _ *strawpb.RequestStart, _ []byte, attempt uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	send(&strawpb.StreamFrame{Attempt: attempt, Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{TargetHost: "example.com", TargetPort: 443}}})
	send(&strawpb.StreamFrame{Attempt: attempt, Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{Status: 200}}})

	offset := uint64(0)
	for remaining := e.size; remaining > 0; {
		n := min(remaining, e.chunk)
		send(&strawpb.StreamFrame{Attempt: attempt, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: make([]byte, n)}}})
		offset += uint64FromInt(n)
		remaining -= n
	}

	return []*strawpb.StreamFrame{{Attempt: attempt, Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}}
}

// TestSDKDecodedRuntimeStreamsLargeResponseUnderPerFrameCredit reproduces the
// download stall Woolworths hit: Control grants credit back per data frame,
// which is what the real dispatcher does, and the worker has to keep streaming
// a response far larger than one frame without wedging.
func TestSDKDecodedRuntimeStreamsLargeResponseUnderPerFrameCredit(t *testing.T) {
	t.Parallel()

	const bodyBytes = 800 << 10

	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{
		Conn:      conn,
		Identity:  Identity{WorkerID: sdkTestWorker},
		Executor:  &bodyStreamExecutor{size: bodyBytes, chunk: 8 << 10},
		SessionID: sdkTestSession,
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}

	// The production defaults: 8 MiB of initial download credit, so the whole
	// body fits inside the initial grant and Control's per-frame top-ups are
	// pure surplus.
	req := &strawpb.AssignRequest{
		Mode:                       strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP,
		InitialUploadCreditBytes:   1 << 20,
		InitialDownloadCreditBytes: 8 << 20,
		MaxInflightDownloadBytes:   16 << 20,
	}
	env := assignmentEnvelope(req)
	frames := make(chan *strawpb.StreamFrame, streamFrameChannelBuffer)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		worker.runDecodedRequest(ctx, cancel, req, env, frames, "e2c")
		close(done)
	}()
	frames <- requestStartFrame(1, "https://example.com/")

	// Stand in for Control: drain published frames and grant credit back for
	// every data frame, exactly as DefaultRequestDispatcher.acceptResponseData
	// does. Control's frame idle timeout is 15s; anything approaching that is
	// the stall.
	received := 0
	c2eSeq := uint64(1)

	for {
		select {
		case frame := <-conn.publishCh:
			if data := frame.GetData(); data != nil {
				received += len(data.GetData())
				c2eSeq++
				credit := &strawpb.StreamFrame{
					StreamSeq: c2eSeq,
					Attempt:   1,
					Payload:   &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: uint64FromInt(len(data.GetData()))}},
				}
				// NATS delivers on one subscription goroutine, so a worker that
				// stops draining c2e backs Control's credit up here. Time it
				// out rather than wedging the test.
				select {
				case frames <- credit:
				case <-time.After(5 * time.Second):
					t.Fatalf("worker stopped draining c2e after %d of %d body bytes", received, bodyBytes)
				}
			}

			if frame.GetEnd() != nil {
				if received != bodyBytes {
					t.Fatalf("received %d body bytes, want %d", received, bodyBytes)
				}

				<-done

				return
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("download stalled after %d of %d body bytes", received, bodyBytes)
		}
	}
}
