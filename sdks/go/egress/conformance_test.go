package egress

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	conformanceWorkerID     = "wrk_conformance"
	conformanceSessionID    = "sess_conformance"
	conformanceDeploymentID = "ten_conformance"
)

type conformanceExecutor struct {
	errorMode bool
}

func (e *conformanceExecutor) Execute(_ context.Context, _ *strawpb.RequestStart, _ []byte, _ uint32, _ func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	if e.errorMode {
		return []*strawpb.StreamFrame{{
			StreamSeq: 1,
			Payload: &strawpb.StreamFrame_Error{Error: &strawpb.ErrorFrame{
				Code: strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED,
				Fact: "conformance_stub_refused",
			}},
		}}
	}

	return []*strawpb.StreamFrame{
		{StreamSeq: 1, Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{
			Status:  200,
			Headers: []*strawpb.Header{{Name: "X-Conformance", Value: []byte("static")}},
		}}},
		{StreamSeq: 2, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: 0, Data: []byte("static-page")}}},
		{StreamSeq: 3, Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}},
	}
}

func TestSDKConformanceRegistrationHeartbeatAssignmentStreamAndExecutorError(t *testing.T) {
	t.Parallel()

	srv := newConformanceWireServer(t, 2_000_000)

	controlConn := mustConnectConformanceNATS(t, srv.URL())
	workerConn := mustConnectConformanceNATS(t, srv.URL())

	registerAndHeartbeatOnControl(t, controlConn)

	id := conformanceTestIdentity(t)
	caps := Capabilities{MaxConcurrency: 4}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sessionID, err := Register(ctx, workerConn, id, caps)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	if sessionID != conformanceSessionID {
		t.Fatalf("sessionID = %q, want %q", sessionID, conformanceSessionID)
	}

	err = Heartbeat(ctx, workerConn, HeartbeatArgs{
		Identity:          id,
		SessionID:         sessionID,
		Health:            strawpb.WorkerHealth_WORKER_HEALTH_READY,
		AvailableCapacity: caps.MaxConcurrency,
		MaxConcurrency:    caps.MaxConcurrency,
	})
	if err != nil {
		t.Fatalf("Heartbeat: %v", err)
	}

	exec := &conformanceExecutor{}

	worker, err := NewWorker(WorkerOptions{Conn: workerConn, Identity: id, Executor: exec, SessionID: sessionID, MaxConcurrency: caps.MaxConcurrency})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}

	stop := make(chan struct{})
	serveDone := make(chan error, 1)

	go func() { serveDone <- worker.Serve(stop) }()

	t.Cleanup(func() {
		close(stop)

		select {
		case err := <-serveDone:
			if err != nil {
				t.Errorf("Worker.Serve: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("Worker.Serve did not return after stop")
		}
	})

	assignSubject, err := AssignmentSubject(conformanceWorkerID, sessionID)
	if err != nil {
		t.Fatalf("AssignmentSubject: %v", err)
	}

	frames := runAssignment(t, controlConn, assignSubject, sessionID, "req_conformance_ok")

	if got := frames[0].GetResponseStart().GetStatus(); got != 200 {
		t.Fatalf("first frame ResponseStart status = %d, want 200", got)
	}

	if got := string(frames[1].GetData().GetData()); got != "static-page" {
		t.Fatalf("second frame data = %q, want static-page", got)
	}

	if frames[2].GetEnd() == nil {
		t.Fatalf("third frame = %#v, want EndFrame", frames[2])
	}

	exec.errorMode = true

	errFrames := runAssignment(t, controlConn, assignSubject, sessionID, "req_conformance_error")
	if got := errFrames[0].GetError().GetCode(); got != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED {
		t.Fatalf("executor error frame code = %v, want upstream_connection_refused", got)
	}
}

func conformanceTestIdentity(t *testing.T) Identity {
	t.Helper()

	return Identity{WorkerID: conformanceWorkerID, ExecutorType: ExecutorTypeREST[strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS]}
}

func mustConnectConformanceNATS(t *testing.T, url string) *nats.Conn {
	t.Helper()

	conn, err := nats.Connect(url, nats.MaxReconnects(0))
	if err != nil {
		t.Fatalf("connect fake NATS: %v", err)
	}

	t.Cleanup(conn.Close)

	return conn
}

func registerAndHeartbeatOnControl(t *testing.T, controlConn *nats.Conn) {
	t.Helper()

	_, err := controlConn.Subscribe(RegistrationSubject(), func(msg *nats.Msg) {
		reply := &strawpb.Envelope{ProtocolMajor: ProtocolMajor, Payload: &strawpb.Envelope_RegisterAck{
			RegisterAck: &strawpb.RegisterAck{Result: &strawpb.RegisterAck_Success{Success: &strawpb.RegisterAckSuccess{SessionId: conformanceSessionID}}},
		}}

		raw, marshalErr := MarshalEnvelope(reply)
		if marshalErr != nil {
			return
		}

		_ = msg.Respond(raw)
	})
	if err != nil {
		t.Fatalf("subscribe registration: %v", err)
	}

	_, err = controlConn.Subscribe(HeartbeatSubject(), func(msg *nats.Msg) {
		reply := &strawpb.Envelope{ProtocolMajor: ProtocolMajor, Payload: &strawpb.Envelope_HeartbeatAck{
			HeartbeatAck: &strawpb.HeartbeatAck{Result: &strawpb.HeartbeatAck_Success{Success: &strawpb.HeartbeatAckSuccess{}}},
		}}

		raw, marshalErr := MarshalEnvelope(reply)
		if marshalErr != nil {
			return
		}

		_ = msg.Respond(raw)
	})
	if err != nil {
		t.Fatalf("subscribe heartbeat: %v", err)
	}

	err = controlConn.Flush()
	if err != nil {
		t.Fatalf("flush control subscriptions: %v", err)
	}
}
