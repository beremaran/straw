package egress

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func TestPrepareRequestStreamCallbackStopsAfterReaderStops(t *testing.T) {
	conn := newAssignmentFakeConn()
	worker := &Worker{conn: conn, id: Identity{WorkerID: sdkTestWorker}, sessionID: sdkTestSession}
	env := &strawpb.Envelope{RequestId: "request-1"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, _, frames, ok := worker.prepareRequestStream(ctx, cancel, env)
	if !ok {
		t.Fatal("prepareRequestStream failed")
	}
	for range streamFrameChannelBuffer {
		frames <- &strawpb.StreamFrame{}
	}

	conn.mu.Lock()
	callback := conn.subHandlers[conn.subscribed[0]]
	conn.mu.Unlock()
	done := make(chan struct{})
	go func() {
		callback(&nats.Msg{})
		close(done)
	}()
	cancel()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Error("NATS callback stayed blocked after the request reader stopped")
		<-frames
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("NATS callback did not finish after the reader drained a frame")
		}
	}
}

func TestSDKWorkerServeSubscribesAndFlushesAssignmentSubject(t *testing.T) {
	t.Parallel()

	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{Conn: conn, Identity: Identity{WorkerID: sdkTestWorker}, Executor: &scriptedExecutor{}, SessionID: sdkTestSession})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}

	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- worker.Serve(stop) }()

	want, err := AssignmentSubject(sdkTestWorker, sdkTestSession)
	if err != nil {
		t.Fatalf("AssignmentSubject: %v", err)
	}
	waitForCondition(t, time.Second, func() bool {
		conn.mu.Lock()
		defer conn.mu.Unlock()

		return len(conn.subscribed) == 1 && conn.subscribed[0] == want && conn.flushes == 1
	})
	close(stop)

	err = <-done
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
}

func TestSDKAssignmentAdmissionAcceptsAndRejects(t *testing.T) {
	t.Parallel()

	req := &strawpb.AssignRequest{
		Mode: strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP,
	}

	if got := EvaluateAssignment(req, Capacity{MaxConcurrency: 2, ActiveRequests: 1, SupportedModes: []strawpb.RequestMode{strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP}}); got != strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED {
		t.Fatalf("accepted assignment code = %v", got)
	}

	if got := EvaluateAssignment(req, Capacity{MaxConcurrency: 1, ActiveRequests: 1}); got != strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_CAPACITY {
		t.Fatalf("capacity rejection code = %v", got)
	}

	if got := EvaluateAssignment(req, Capacity{Draining: true}); got != strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_DRAINING {
		t.Fatalf("draining rejection code = %v", got)
	}

	if got := EvaluateAssignment(req, Capacity{SupportedModes: []strawpb.RequestMode{strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL}}); got != strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_UNSUPPORTED {
		t.Fatalf("unsupported rejection code = %v", got)
	}
}

func TestSDKAssignmentResponsesPreserveNegotiatedMinor(t *testing.T) {
	t.Parallel()

	conn := newAssignmentFakeConn()
	worker := &Worker{conn: conn}
	for _, minor := range []uint32{1, 2} {
		env := assignmentEnvelope(&strawpb.AssignRequest{})
		env.ProtocolMinor = minor
		worker.publish("e2c", env, []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}})

		conn.mu.Lock()
		published := conn.envelopes[len(conn.envelopes)-1]
		conn.mu.Unlock()
		if got := published.GetProtocolMinor(); got != minor {
			t.Fatalf("stream envelope minor = %d, want %d", got, minor)
		}
		if got := egressproto.AssignmentAckEnvelope(env, &strawpb.AssignAck{Code: strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED}).GetProtocolMinor(); got != minor {
			t.Fatalf("assignment ack minor = %d, want %d", got, minor)
		}
	}
}

func TestSDKStreamValidatorRejectsSequenceGapAndAcceptsDuplicate(t *testing.T) {
	t.Parallel()

	validator := NewStreamValidatorWithOptions(StreamValidatorOptions{InitialCredit: 4})
	first := &strawpb.StreamFrame{StreamSeq: 1, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: 0, Data: []byte("a")}}}

	if got := validator.Accept(first); got != FrameAccepted {
		t.Fatalf("first frame outcome = %v", got)
	}

	duplicate := &strawpb.StreamFrame{StreamSeq: 1, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: 0, Data: []byte("a")}}}
	if got := validator.Accept(duplicate); got != FrameDuplicate {
		t.Fatalf("duplicate frame outcome = %v", got)
	}

	gap := &strawpb.StreamFrame{StreamSeq: 3, Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}
	if got := validator.Accept(gap); got != FrameSequenceGap {
		t.Fatalf("gap frame outcome = %v", got)
	}
}
