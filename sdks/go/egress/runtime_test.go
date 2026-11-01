package egress

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func runtimeTestIdentity(t *testing.T, workerID string) Identity {
	t.Helper()

	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	return Identity{WorkerID: workerID, CredentialID: "cred_runtime", ExecutorType: "egress", PrivateKey: priv}
}

type fakeNATSConn struct {
	mu      sync.Mutex
	handler func(subject string, data []byte) (*strawpb.Envelope, error)
}

type cancellationNATSConn struct {
	fakeNATSConn
	started chan struct{}
	release chan struct{}
}

func (c *cancellationNATSConn) Request(string, []byte, time.Duration) (*nats.Msg, error) {
	close(c.started)
	<-c.release

	return &nats.Msg{Data: []byte("reply")}, nil
}

func (c *cancellationNATSConn) RequestWithContext(ctx context.Context, _ string, _ []byte) (*nats.Msg, error) {
	close(c.started)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.release:
		return &nats.Msg{Data: []byte("reply")}, nil
	}
}

func (c *fakeNATSConn) RequestWithContext(ctx context.Context, subject string, data []byte) (*nats.Msg, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	handler := c.handler
	c.mu.Unlock()

	if handler == nil {
		return nil, errors.New("no handler")
	}

	env, err := handler(subject, data)
	if err != nil {
		return nil, err
	}

	raw, err := MarshalEnvelope(env)
	if err != nil {
		return nil, err
	}

	return &nats.Msg{Data: raw}, nil
}

func (c *fakeNATSConn) Subscribe(string, nats.MsgHandler) (*nats.Subscription, error) {
	return nil, errors.New("subscribe not implemented")
}

func (c *fakeNATSConn) Flush() error { return nil }

func (c *fakeNATSConn) Publish(string, []byte) error {
	return errors.New("publish not implemented")
}

func TestRequestStopsWhenContextIsCancelledInFlight(t *testing.T) {
	t.Parallel()

	conn := &cancellationNATSConn{started: make(chan struct{}), release: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := request(ctx, conn, "subject", nil, time.Second)
		done <- err
	}()

	<-conn.started
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("request error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		close(conn.release)
		<-done
		t.Fatal("request did not stop after its context was cancelled")
	}
}

func TestRequestUsesTimeoutWhenContextHasNoDeadline(t *testing.T) {
	t.Parallel()

	conn := &cancellationNATSConn{started: make(chan struct{}), release: make(chan struct{})}
	_, err := request(context.Background(), conn, "subject", nil, 10*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("request error = %v, want context.DeadlineExceeded", err)
	}
}

func assertDistinctNonces(t *testing.T, nonces [][]byte) {
	t.Helper()

	for i := range nonces {
		if len(nonces[i]) == 0 {
			t.Fatalf("registration attempt %d carried an empty nonce", i+1)
		}

		for j := i + 1; j < len(nonces); j++ {
			if bytes.Equal(nonces[i], nonces[j]) {
				t.Fatalf("registration attempts %d and %d reused the same nonce", i+1, j+1)
			}
		}
	}
}

func TestUnmarshalRuntimeConfigSnapshotReadsWorkerFields(t *testing.T) {
	t.Parallel()

	data := []byte(`{"configVersion":"7","workerSettings":[{"workerId":"worker-a","enabled":false,"draining":true}]}`)
	snapshot, err := unmarshalRuntimeConfigSnapshot(data)
	if err != nil {
		t.Fatalf("unmarshalRuntimeConfigSnapshot() error = %v", err)
	}
	if snapshot.GetConfigVersion() != 7 || len(snapshot.GetWorkerSettings()) != 1 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	setting := snapshot.GetWorkerSettings()[0]
	if setting.GetWorkerId() != "worker-a" || setting.GetEnabled() || !setting.GetDraining() {
		t.Fatalf("worker setting = %+v", setting)
	}
}

func TestRegisterWithRetrySucceedsAfterTransientFailures(t *testing.T) {
	t.Parallel()

	var (
		mu       sync.Mutex
		nonces   [][]byte
		attempts int
	)

	conn := &fakeNATSConn{}
	conn.handler = func(subject string, data []byte) (*strawpb.Envelope, error) {
		if subject != RegistrationSubject() {
			t.Fatalf("subject = %q, want %q", subject, RegistrationSubject())
		}

		env, err := UnmarshalEnvelope(data)
		if err != nil {
			return nil, err
		}

		mu.Lock()
		attempts++
		n := attempts
		nonces = append(nonces, append([]byte(nil), env.GetRegisterRequest().GetNonce()...))
		mu.Unlock()

		reply := &strawpb.Envelope{ProtocolMajor: ProtocolMajor}
		if n >= 3 {
			reply.Payload = &strawpb.Envelope_RegisterAck{RegisterAck: &strawpb.RegisterAck{Ok: true, SessionId: "sess_retry"}}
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

	assertDistinctNonces(t, nonces)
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
			if got := env.GetRegisterRequest().GetProtocolMinor(); got != ProtocolMinor {
				t.Fatalf("register request minor = %d, want %d", got, ProtocolMinor)
			}

			return &strawpb.Envelope{ProtocolMajor: ProtocolMajor, ProtocolMinor: ProtocolMinor, Payload: &strawpb.Envelope_RegisterAck{RegisterAck: &strawpb.RegisterAck{Ok: true, SessionId: "sess_minor"}}}, nil
		case HeartbeatSubject():
			return &strawpb.Envelope{ProtocolMajor: ProtocolMajor, ProtocolMinor: ProtocolMinor, Payload: &strawpb.Envelope_HeartbeatAck{HeartbeatAck: &strawpb.HeartbeatAck{Ok: true}}}, nil
		default:
			return nil, errors.New("unexpected subject")
		}
	}

	id := runtimeTestIdentity(t, "minor_worker")
	sessionID, err := Register(context.Background(), conn, id, Capabilities{MaxConcurrency: 1})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	err = Heartbeat(context.Background(), conn, id, sessionID, strawpb.WorkerHealth_WORKER_HEALTH_READY, 0, 1, 1, false)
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
				Ok:    false,
				Error: rejectionReason,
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
				Ok:    false,
				Error: rejectionReason,
			}},
		}, nil
	}

	err := Heartbeat(context.Background(), conn, runtimeTestIdentity(t, "rejected_worker"), "session", strawpb.WorkerHealth_WORKER_HEALTH_READY, 0, 1, 1, false)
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

func TestRunReregistersWhenControlForgetsSession(t *testing.T) {
	t.Parallel()

	var (
		mu             sync.Mutex
		nonces         [][]byte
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

			nonces = append(nonces, append([]byte(nil), env.GetRegisterRequest().GetNonce()...))
			mu.Unlock()

			return &strawpb.Envelope{
				ProtocolMajor: ProtocolMajor,
				Payload:       &strawpb.Envelope_RegisterAck{RegisterAck: &strawpb.RegisterAck{Ok: true, SessionId: sessionID}},
			}, nil
		case HeartbeatSubject():
			hb := env.GetHeartbeatRequest()
			ack := &strawpb.HeartbeatAck{Ok: false, Error: "unknown_worker_session"}
			if hb.GetSessionId() == "sess_live" {
				ack = &strawpb.HeartbeatAck{Ok: true}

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

	assertDistinctNonces(t, nonces)
}

type fakeAssignmentServer struct{}

func newFakeAssignmentServer(string, uint32) (AssignmentServer, error) {
	return fakeAssignmentServer{}, nil
}

func (fakeAssignmentServer) ActiveRequests() uint32 { return 0 }

func (fakeAssignmentServer) Serve(stop <-chan struct{}) error {
	<-stop

	return nil
}

func waitForCondition(t *testing.T, timeout time.Duration, ok func() bool) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatal("condition timed out")
}
