package egress

import (
	"context"
	"testing"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

type bodyStreamExecutor struct {
	size  int
	chunk int
}

func (e *bodyStreamExecutor) Execute(_ context.Context, _ *strawpb.RequestStart, _ []byte, _ uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	send(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{TargetHost: "example.com", TargetPort: 443}}})
	send(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{Status: 200}}})

	offset := uint64(0)
	for remaining := e.size; remaining > 0; {
		n := min(remaining, e.chunk)
		send(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: make([]byte, n)}}})
		offset += egressproto.Uint64FromInt(n)
		remaining -= n
	}

	return []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}}
}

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

	req := &strawpb.AssignRequest{
		Mode:                       strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP,
		InitialUploadCreditBytes:   1 << 20,
		InitialDownloadCreditBytes: 8 << 20,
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
					Payload:   &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: egressproto.Uint64FromInt(len(data.GetData()))}},
				}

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
