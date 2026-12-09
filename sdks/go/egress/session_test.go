package egress

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestRunReregistersWhenControlForgetsSession(t *testing.T) {
	t.Parallel()

	var (
		mu             sync.Mutex
		registrations  int
		liveHeartbeats int
		drainingSeen   bool
	)

	conn := &fakeNATSConn{}
	conn.handler = func(subject string, data []byte) (*strawpb.Envelope, error) {
		env, err := UnmarshalEnvelope(data)
		if err != nil {
			return nil, err
		}

		switch subject {
		case RegistrationSubject():
			mu.Lock()
			registrations++

			sessionID := "sess_dead"
			if registrations > 1 {
				sessionID = "sess_live"
			}

			mu.Unlock()

			return &strawpb.Envelope{
				ProtocolMajor: ProtocolMajor,
				Payload:       &strawpb.Envelope_RegisterAck{RegisterAck: &strawpb.RegisterAck{Result: &strawpb.RegisterAck_Success{Success: &strawpb.RegisterAckSuccess{SessionId: sessionID}}}},
			}, nil
		case HeartbeatSubject():
			hb := env.GetHeartbeatRequest()
			ack := &strawpb.HeartbeatAck{Result: &strawpb.HeartbeatAck_ErrorMessage{ErrorMessage: "unknown_worker_session"}}
			if hb.GetSessionId() == "sess_live" {
				ack = &strawpb.HeartbeatAck{Result: &strawpb.HeartbeatAck_Success{Success: &strawpb.HeartbeatAckSuccess{}}}

				mu.Lock()
				liveHeartbeats++
				drainingSeen = drainingSeen || hb.GetDraining()
				mu.Unlock()
			}

			return &strawpb.Envelope{
				ProtocolMajor: ProtocolMajor,
				Payload:       &strawpb.Envelope_HeartbeatAck{HeartbeatAck: ack},
			}, nil
		default:
			return nil, errors.New("unexpected subject")
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ready := &atomic.Bool{}
	runDone := make(chan error, 1)

	go func() {
		runDone <- Run(ctx, conn, runtimeTestIdentity(t, "forget_worker"), Capabilities{MaxConcurrency: 1}, 5*time.Millisecond, ready, newFakeAssignmentServer)
	}()

	waitForCondition(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()

		return registrations >= 2 && liveHeartbeats >= 1 && ready.Load()
	})

	cancel()

	select {
	case runErr := <-runDone:
		if runErr != nil {
			t.Fatalf("Run returned error = %v", runErr)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not return after ctx cancel")
	}

	if ready.Load() {
		t.Fatal("ready still true after Run returned")
	}

	mu.Lock()
	defer mu.Unlock()

	if !drainingSeen {
		t.Fatal("final draining heartbeat was not sent")
	}
}
