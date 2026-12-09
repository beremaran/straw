package egress

import (
	"context"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestSDKDecodedRuntimeStreamsResponseAndHonorsDownloadCredit(t *testing.T) {
	t.Parallel()

	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{
		Conn:      conn,
		Identity:  Identity{WorkerID: sdkTestWorker},
		Executor:  &scriptedExecutor{stream: []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Data: []byte("ab")}}}}, result: []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}}},
		SessionID: sdkTestSession,
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	req := &strawpb.AssignRequest{Mode: strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP, InitialUploadCreditBytes: 1 << 20, InitialDownloadCreditBytes: 1}
	env := assignmentEnvelope(req)
	frames := make(chan *strawpb.StreamFrame, 4)
	c2e, _ := StreamSubject("sdk_req", sdkTestWorker, sdkTestSession, DirectionControlToExecutor)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		worker.runDecodedRequest(ctx, cancel, req, env, frames, "e2c")
		close(done)
	}()
	frames <- requestStartFrame(1, "http://example.com/")

	first := conn.nextFrame(t)
	if first.GetOutboundStart() == nil {
		t.Fatalf("first frame = %#v, want OutboundStart", first)
	}
	data := conn.nextFrame(t)
	if got := string(data.GetData().GetData()); got != "a" {
		t.Fatalf("data = %q, want a", got)
	}
	select {
	case frame := <-conn.publishCh:
		t.Fatalf("unexpected frame without credit on %s: %#v", c2e, frame)
	case <-time.After(50 * time.Millisecond):
	}
	frames <- &strawpb.StreamFrame{StreamSeq: 2, Payload: &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: 1}}}
	if got := string(conn.nextFrame(t).GetData().GetData()); got != "b" {
		t.Fatalf("data = %q, want b", got)
	}
	if conn.nextFrame(t).GetEnd() == nil {
		t.Fatal("missing EndFrame")
	}
	<-done
}

func TestSDKDecodedRuntimePreservesExecutedFingerprintOnWire(t *testing.T) {
	t.Parallel()

	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{
		Conn:      conn,
		Identity:  Identity{WorkerID: sdkTestWorker},
		Executor:  &scriptedExecutor{outboundProfile: assignmentTestChrome120},
		SessionID: sdkTestSession,
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}

	req := &strawpb.AssignRequest{Mode: strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP, InitialUploadCreditBytes: 1 << 20, InitialDownloadCreditBytes: 1 << 20}
	env := assignmentEnvelope(req)
	frames := make(chan *strawpb.StreamFrame, 4)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		worker.runDecodedRequest(ctx, cancel, req, env, frames, "e2c")
		close(done)
	}()
	frames <- requestStartFrame(1, "http://example.com/")

	first := conn.nextFrame(t)
	if got := first.GetOutboundStart().GetExecutedFingerprintProfile(); got != assignmentTestChrome120 {
		t.Fatalf("executed fingerprint = %q, want chrome_120", got)
	}
	frames <- &strawpb.StreamFrame{StreamSeq: 2, Payload: &strawpb.StreamFrame_Cancel{Cancel: &strawpb.CancelFrame{Reason: testCancel}}}
	<-done
}

func TestSDKDecodedRuntimeCancellationAndExecutorError(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{Conn: conn, Identity: Identity{WorkerID: sdkTestWorker}, Executor: &scriptedExecutor{started: started, block: make(chan struct{})}, SessionID: sdkTestSession})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	req := &strawpb.AssignRequest{Mode: strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP, InitialUploadCreditBytes: 1 << 20, InitialDownloadCreditBytes: 1 << 20}
	env := assignmentEnvelope(req)
	frames := make(chan *strawpb.StreamFrame, 4)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		worker.runDecodedRequest(ctx, cancel, req, env, frames, "e2c")
		close(done)
	}()
	frames <- requestStartFrame(1, "http://example.com/")
	<-started
	frames <- &strawpb.StreamFrame{StreamSeq: 2, Payload: &strawpb.StreamFrame_Cancel{Cancel: &strawpb.CancelFrame{Reason: testCancel}}}

	var cancelled *strawpb.StreamFrame
	for cancelled == nil {
		frame := conn.nextFrame(t)
		if frame.GetCancelled() != nil {
			cancelled = frame
		}
	}
	if got := cancelled.GetCancelled().GetReason(); got != testCancel {
		t.Fatalf("cancel reason = %q", got)
	}
	<-done

	conn = newAssignmentFakeConn()
	worker.conn = conn
	worker.executor = &scriptedExecutor{result: []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_Error{Error: &strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE}}}}}
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	worker.runDecodedRequest(ctx, cancel, req, env, framesWith(requestStartFrame(1, "http://example.com/")), "e2c")
	var errFrame *strawpb.ErrorFrame
	for errFrame == nil {
		errFrame = conn.nextFrame(t).GetError()
	}
	if got := errFrame.GetCode(); got != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE {
		t.Fatalf("error code = %v, want upstream_dns_failure", got)
	}
}
