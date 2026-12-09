package egress

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestRegisterWithRetrySucceedsAfterTransientFailures(t *testing.T) {
	t.Parallel()

	var (
		mu       sync.Mutex
		attempts int
	)

	conn := &fakeNATSConn{}
	conn.handler = func(subject string, data []byte) (*strawpb.Envelope, error) {
		if subject != RegistrationSubject() {
			t.Fatalf("subject = %q, want %q", subject, RegistrationSubject())
		}

		_, err := UnmarshalEnvelope(data)
		if err != nil {
			return nil, err
		}

		mu.Lock()
		attempts++
		n := attempts
		mu.Unlock()

		reply := &strawpb.Envelope{ProtocolMajor: ProtocolMajor}
		if n >= 3 {
			reply.Payload = &strawpb.Envelope_RegisterAck{RegisterAck: &strawpb.RegisterAck{Result: &strawpb.RegisterAck_Success{Success: &strawpb.RegisterAckSuccess{SessionId: "sess_retry"}}}}
		}

		return reply, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	sessionID, err := registerWithRetry(ctx, conn, runtimeTestIdentity(t, "retry_worker"), Capabilities{MaxConcurrency: 1}, time.Millisecond, 4*time.Millisecond)
	if err != nil {
		t.Fatalf("registerWithRetry: %v", err)
	}

	if sessionID != "sess_retry" {
		t.Fatalf("sessionID = %q, want sess_retry", sessionID)
	}

	mu.Lock()
	defer mu.Unlock()

	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
}

func TestRegisterAndHeartbeatEnvelopesCarryProtocolMinor(t *testing.T) {
	t.Parallel()

	conn := &fakeNATSConn{}
	conn.handler = func(subject string, data []byte) (*strawpb.Envelope, error) {
		env, err := UnmarshalEnvelope(data)
		if err != nil {
			return nil, err
		}
		if env.GetProtocolMajor() != ProtocolMajor || env.GetProtocolMinor() != ProtocolMinor {
			t.Fatalf("envelope protocol = %d.%d, want %d.%d", env.GetProtocolMajor(), env.GetProtocolMinor(), ProtocolMajor, ProtocolMinor)
		}

		switch subject {
		case RegistrationSubject():
			return &strawpb.Envelope{ProtocolMajor: ProtocolMajor, ProtocolMinor: ProtocolMinor, Payload: &strawpb.Envelope_RegisterAck{RegisterAck: &strawpb.RegisterAck{Result: &strawpb.RegisterAck_Success{Success: &strawpb.RegisterAckSuccess{SessionId: "sess_minor"}}}}}, nil
		case HeartbeatSubject():
			return &strawpb.Envelope{ProtocolMajor: ProtocolMajor, ProtocolMinor: ProtocolMinor, Payload: &strawpb.Envelope_HeartbeatAck{HeartbeatAck: &strawpb.HeartbeatAck{Result: &strawpb.HeartbeatAck_Success{Success: &strawpb.HeartbeatAckSuccess{}}}}}, nil
		default:
			return nil, errors.New("unexpected subject")
		}
	}

	id := runtimeTestIdentity(t, "minor_worker")
	sessionID, err := Register(context.Background(), conn, id, Capabilities{MaxConcurrency: 1})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	err = Heartbeat(context.Background(), conn, HeartbeatArgs{
		Identity:          id,
		SessionID:         sessionID,
		Health:            strawpb.WorkerHealth_WORKER_HEALTH_READY,
		AvailableCapacity: 1,
		MaxConcurrency:    1,
	})
	if err != nil {
		t.Fatalf("Heartbeat: %v", err)
	}
}

func TestRegisterIncludesRejectionReason(t *testing.T) {
	t.Parallel()

	const rejectionReason = "unsupported_worker_version"
	conn := &fakeNATSConn{}
	conn.handler = func(string, []byte) (*strawpb.Envelope, error) {
		return &strawpb.Envelope{
			ProtocolMajor: ProtocolMajor,
			Payload: &strawpb.Envelope_RegisterAck{RegisterAck: &strawpb.RegisterAck{
				Result: &strawpb.RegisterAck_ErrorMessage{ErrorMessage: rejectionReason},
			}},
		}, nil
	}

	_, err := Register(context.Background(), conn, runtimeTestIdentity(t, "rejected_worker"), Capabilities{MaxConcurrency: 1})
	if !errors.Is(err, errRegistrationRejected) {
		t.Fatalf("Register error = %v, want errRegistrationRejected", err)
	}
	if !strings.Contains(err.Error(), rejectionReason) {
		t.Fatalf("Register error = %q, want it to include %q", err, rejectionReason)
	}
}

func TestHeartbeatIncludesRejectionReason(t *testing.T) {
	t.Parallel()

	const rejectionReason = "unknown_worker_session"
	conn := &fakeNATSConn{}
	conn.handler = func(string, []byte) (*strawpb.Envelope, error) {
		return &strawpb.Envelope{
			ProtocolMajor: ProtocolMajor,
			Payload: &strawpb.Envelope_HeartbeatAck{HeartbeatAck: &strawpb.HeartbeatAck{
				Result: &strawpb.HeartbeatAck_ErrorMessage{ErrorMessage: rejectionReason},
			}},
		}, nil
	}

	err := Heartbeat(context.Background(), conn, HeartbeatArgs{
		Identity:          runtimeTestIdentity(t, "rejected_worker"),
		SessionID:         "session",
		Health:            strawpb.WorkerHealth_WORKER_HEALTH_READY,
		AvailableCapacity: 1,
		MaxConcurrency:    1,
	})
	if !errors.Is(err, errHeartbeatRejected) {
		t.Fatalf("Heartbeat error = %v, want errHeartbeatRejected", err)
	}
	if !strings.Contains(err.Error(), rejectionReason) {
		t.Fatalf("Heartbeat error = %q, want it to include %q", err, rejectionReason)
	}
}

func TestRegisterWithRetryStopsOnContextCancel(t *testing.T) {
	t.Parallel()

	conn := &fakeNATSConn{}
	conn.handler = func(string, []byte) (*strawpb.Envelope, error) {
		return &strawpb.Envelope{ProtocolMajor: ProtocolMajor}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()

	_, err := registerWithRetry(ctx, conn, runtimeTestIdentity(t, "cancel_worker"), Capabilities{MaxConcurrency: 1}, time.Hour, time.Hour)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("registerWithRetry error = %v, want context.DeadlineExceeded", err)
	}
}
