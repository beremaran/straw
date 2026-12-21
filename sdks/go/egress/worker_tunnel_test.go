package egress

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func TestSDKRawTunnelRuntimeDataFlowAndUploadCredit(t *testing.T) {
	t.Parallel()

	local, remote := net.Pipe()
	defer func() { _ = remote.Close() }()

	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{
		Conn:      conn,
		Identity:  Identity{WorkerID: sdkTestWorker},
		Executor:  &scriptedExecutor{},
		Tunnels:   fakeTunnelOpener{conn: local, target: TunnelTarget{Host: testTunnelHost, Port: 443, UpstreamProxyID: testUpstreamProxyID}},
		SessionID: sdkTestSession,
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}

	req := &strawpb.AssignRequest{Mode: strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL, InitialUploadCreditBytes: 1 << 20, InitialDownloadCreditBytes: 1 << 20}
	env := assignmentEnvelope(req)
	frames := make(chan *strawpb.StreamFrame, 4)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		worker.runDecodedRequest(ctx, cancel, req, env, frames, "e2c")
		close(done)
	}()

	frames <- rawTunnelStartFrame(1)
	if frame := conn.nextFrame(t); frame.GetOutboundStart().GetTargetHost() != testTunnelHost || frame.GetOutboundStart().GetUpstreamProxyId() != testUpstreamProxyID {
		t.Fatalf("first frame = %#v, want tunnel OutboundStart with proxy-1", frame)
	}
	if frame := conn.nextFrame(t); frame.GetResponseStart().GetStatus() != 200 {
		t.Fatalf("second frame = %#v, want 200 ResponseStart", frame)
	}

	frames <- &strawpb.StreamFrame{StreamSeq: 2, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: 0, Data: []byte("up")}}}
	buf := make([]byte, 2)
	_, err = io.ReadFull(remote, buf)
	if err != nil {
		t.Fatalf("read tunnel upload: %v", err)
	}
	if string(buf) != "up" {
		t.Fatalf("tunnel upload = %q, want up", buf)
	}
	if frame := conn.nextFrame(t); frame.GetCredit().GetUploadCreditBytes() != 2 {
		t.Fatalf("upload credit frame = %#v, want 2 bytes", frame)
	}

	go func() { _, _ = remote.Write([]byte("down")) }()
	if frame := nextPublishedData(t, conn); string(frame.GetData().GetData()) != "down" {
		t.Fatalf("download frame = %#v, want down data", frame)
	}
	_ = remote.Close()
	if frame := nextPublishedEnd(t, conn); frame.GetEnd() == nil {
		t.Fatalf("terminal frame = %#v, want EndFrame", frame)
	}
	<-done
}

func TestSDKRawTunnelRuntimeDownloadCreditAndCancellation(t *testing.T) {
	t.Parallel()

	local, remote := net.Pipe()
	defer func() { _ = remote.Close() }()

	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{
		Conn:      conn,
		Identity:  Identity{WorkerID: sdkTestWorker},
		Executor:  &scriptedExecutor{},
		Tunnels:   fakeTunnelOpener{conn: local, target: TunnelTarget{Host: testTunnelHost, Port: 443}},
		SessionID: sdkTestSession,
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}

	req := &strawpb.AssignRequest{Mode: strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL, InitialUploadCreditBytes: 1 << 20, InitialDownloadCreditBytes: 1}
	env := assignmentEnvelope(req)
	frames := make(chan *strawpb.StreamFrame, 4)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		worker.runDecodedRequest(ctx, cancel, req, env, frames, "e2c")
		close(done)
	}()

	frames <- rawTunnelStartFrame(1)
	_ = conn.nextFrame(t)
	_ = conn.nextFrame(t)

	go func() { _, _ = remote.Write([]byte("ab")) }()
	if got := string(nextPublishedData(t, conn).GetData().GetData()); got != "a" {
		t.Fatalf("first download = %q, want a", got)
	}
	select {
	case frame := <-conn.publishCh:
		t.Fatalf("unexpected frame before credit: %#v", frame)
	case <-time.After(50 * time.Millisecond):
	}
	frames <- &strawpb.StreamFrame{StreamSeq: 2, Payload: &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: 1}}}
	if got := string(nextPublishedData(t, conn).GetData().GetData()); got != "b" {
		t.Fatalf("second download = %q, want b", got)
	}

	frames <- &strawpb.StreamFrame{StreamSeq: 3, Payload: &strawpb.StreamFrame_Cancel{Cancel: &strawpb.CancelFrame{Reason: testCancel}}}
	if got := nextPublishedCancelled(t, conn).GetCancelled().GetReason(); got != testCancel {
		t.Fatalf("cancel reason = %q, want %s", got, testCancel)
	}
	<-done
}

func TestSDKRawTunnelWriteFailureUsesSafeFact(t *testing.T) {
	t.Parallel()

	local, remote := net.Pipe()
	_ = remote.Close()
	defer func() { _ = local.Close() }()

	conn := newAssignmentFakeConn()
	stream := rawTunnelStream{
		worker:  &Worker{conn: conn},
		env:     assignmentEnvelope(&strawpb.AssignRequest{}),
		subject: "e2c",
		conn:    local,
		builder: egressproto.NewFrameBuilder(),
	}
	if !stream.handleData(context.Background(), &strawpb.DataFrame{Data: []byte("write")}) {
		t.Fatal("write failure did not terminate the stream")
	}
	fact := conn.nextFrame(t).GetError().GetFact()
	if fact != upstreamResetBeforeHeaders {
		t.Fatalf("error fact = %q, want fixed safe fact", fact)
	}
}
