package egress

import (
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func runAssignment(t *testing.T, controlConn *nats.Conn, assignSubject, sessionID, requestID string) []*strawpb.StreamFrame {
	t.Helper()

	e2cSubject, err := StreamSubject(requestID, conformanceWorkerID, sessionID, DirectionExecutorToControl)
	if err != nil {
		t.Fatalf("e2c StreamSubject: %v", err)
	}

	c2eSubject, err := StreamSubject(requestID, conformanceWorkerID, sessionID, DirectionControlToExecutor)
	if err != nil {
		t.Fatalf("c2e StreamSubject: %v", err)
	}

	received := make(chan *strawpb.StreamFrame, 8)

	e2cSub, err := controlConn.Subscribe(e2cSubject, func(msg *nats.Msg) {
		env, decodeErr := UnmarshalEnvelope(msg.Data)
		if decodeErr != nil {
			return
		}

		received <- env.GetStreamFrame()
	})
	if err != nil {
		t.Fatalf("subscribe e2c: %v", err)
	}

	t.Cleanup(func() { _ = e2cSub.Unsubscribe() })

	err = controlConn.Flush()
	if err != nil {
		t.Fatalf("flush e2c subscription: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)

	assign := &strawpb.AssignRequest{
		Mode:                       strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP,
		InitialUploadCreditBytes:   1 << 20,
		InitialDownloadCreditBytes: 1 << 20,
	}

	assignEnv := &strawpb.Envelope{
		RequestId:      requestID,
		DeploymentId:   conformanceDeploymentID,
		DeadlineUnixMs: deadline.UnixMilli(),
		ProtocolMajor:  ProtocolMajor,
		Attempt:        1,
		Payload:        &strawpb.Envelope_AssignRequest{AssignRequest: assign},
	}

	assignRaw, err := MarshalEnvelope(assignEnv)
	if err != nil {
		t.Fatalf("marshal AssignRequest: %v", err)
	}

	ack := waitForAssignAck(t, controlConn, assignSubject, assignRaw)
	if ack.GetCode() != strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED {
		t.Fatalf("AssignAck code = %v, want ACCEPTED", ack.GetCode())
	}

	start := &strawpb.StreamFrame{
		StreamSeq: 1,
		Payload: &strawpb.StreamFrame_RequestStart{RequestStart: &strawpb.RequestStart{
			Method:            "GET",
			Url:               "http://example.invalid/conformance",
			DestinationPolicy: &strawpb.DestinationPolicy{ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL},
		}},
	}

	startEnv := &strawpb.Envelope{
		RequestId:      requestID,
		DeploymentId:   conformanceDeploymentID,
		DeadlineUnixMs: deadline.UnixMilli(),
		ProtocolMajor:  ProtocolMajor,
		Attempt:        1,
		Payload:        &strawpb.Envelope_StreamFrame{StreamFrame: start},
	}

	startRaw, err := MarshalEnvelope(startEnv)
	if err != nil {
		t.Fatalf("marshal RequestStart: %v", err)
	}

	err = controlConn.Publish(c2eSubject, startRaw)
	if err != nil {
		t.Fatalf("publish RequestStart: %v", err)
	}

	return collectUntilTerminal(t, received)
}

func waitForAssignAck(t *testing.T, controlConn *nats.Conn, subject string, raw []byte) *strawpb.AssignAck {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		msg, err := controlConn.Request(subject, raw, 100*time.Millisecond)
		if err == nil {
			env, decodeErr := UnmarshalEnvelope(msg.Data)
			if decodeErr != nil {
				t.Fatalf("unmarshal AssignAck: %v", decodeErr)
			}

			ack := env.GetAssignAck()
			if ack == nil {
				t.Fatalf("assign reply carried no AssignAck: %#v", env)
			}

			return ack
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("assign request to %s never got a response", subject)

	return nil
}

func collectUntilTerminal(t *testing.T, received <-chan *strawpb.StreamFrame) []*strawpb.StreamFrame {
	t.Helper()

	var frames []*strawpb.StreamFrame

	deadline := time.After(5 * time.Second)

	for {
		select {
		case frame := <-received:
			frames = append(frames, frame)

			switch frame.GetPayload().(type) {
			case *strawpb.StreamFrame_End, *strawpb.StreamFrame_Error, *strawpb.StreamFrame_Cancelled:
				return frames
			}
		case <-deadline:
			t.Fatalf("timed out waiting for terminal frame, got %d frames", len(frames))

			return frames
		}
	}
}
