package egress

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	defaultHeartbeatInterval  = 5 * time.Second
	registerTimeout           = 5 * time.Second
	heartbeatTimeout          = 5 * time.Second
	registerBackoffFloor      = 1 * time.Second
	registerBackoffMax        = 30 * time.Second
	registerBackoffFactor     = 2
	runtimeSnapshotSubject    = "straw.v1.config.snapshot"
	runtimeSnapshotAckSubject = "straw.v1.config.ack"
)
const RuntimeConfigStatusApplied = "applied"

type NATSConn interface {
	RequestWithContext(ctx context.Context, subject string, data []byte) (*nats.Msg, error)
	Subscribe(subject string, cb nats.MsgHandler) (*nats.Subscription, error)
	Flush() error
	Publish(subject string, data []byte) error
}
type AssignmentServer interface {
	ActiveRequests() uint32
	Serve(stop <-chan struct{}) error
}
type runtimeController interface {
	SetDraining(draining bool)
	Draining() bool
}
type AssignmentFactory func(sessionID string, maxConcurrency uint32) (AssignmentServer, error)

func Register(ctx context.Context, conn NATSConn, id Identity, caps Capabilities) (string, error) {
	req, err := BuildRegisterRequest(id, caps)
	if err != nil {
		return "", fmt.Errorf("build register request: %w", err)
	}

	env := &strawpb.Envelope{
		ProtocolMajor: ProtocolMajor,
		ProtocolMinor: ProtocolMinor,
		Payload:       &strawpb.Envelope_RegisterRequest{RegisterRequest: req},
	}

	raw, err := MarshalEnvelope(env)
	if err != nil {
		return "", fmt.Errorf("marshal envelope: %w", err)
	}

	reply, err := request(ctx, conn, RegistrationSubject(), raw, registerTimeout)
	if err != nil {
		return "", err
	}

	resp, err := UnmarshalEnvelope(reply)
	if err != nil {
		return "", fmt.Errorf("unmarshal envelope: %w", err)
	}

	ack := resp.GetRegisterAck()
	if ack == nil {
		return "", errRegisterAckMissing
	}

	if ack.GetSuccess() == nil {
		return "", fmt.Errorf("%w: %s", errRegistrationRejected, ack.GetErrorMessage())
	}

	sessionID := ack.GetSuccess().GetSessionId()
	if sessionID == "" {
		return "", errRegistrationNoSession
	}

	return sessionID, nil
}

func Heartbeat(ctx context.Context, conn NATSConn, args HeartbeatArgs) error {
	hb := BuildHeartbeat(args)

	env := &strawpb.Envelope{
		ProtocolMajor: ProtocolMajor,
		ProtocolMinor: ProtocolMinor,
		Payload:       &strawpb.Envelope_HeartbeatRequest{HeartbeatRequest: hb},
	}

	raw, err := MarshalEnvelope(env)
	if err != nil {
		return fmt.Errorf("marshal envelope: %w", err)
	}

	reply, err := request(ctx, conn, HeartbeatSubject(), raw, heartbeatTimeout)
	if err != nil {
		return err
	}

	resp, err := UnmarshalEnvelope(reply)
	if err != nil {
		return fmt.Errorf("unmarshal envelope: %w", err)
	}

	ack := resp.GetHeartbeatAck()
	if ack == nil {
		return errHeartbeatAckMissing
	}

	if ack.GetSuccess() == nil {
		return fmt.Errorf("%w: %s", errHeartbeatRejected, ack.GetErrorMessage())
	}

	return nil
}

func Run(ctx context.Context, conn NATSConn, id Identity, caps Capabilities, heartbeatInterval time.Duration, ready *atomic.Bool, newAssignmentServer AssignmentFactory) error {
	if heartbeatInterval <= 0 {
		heartbeatInterval = defaultHeartbeatInterval
	}

	if newAssignmentServer == nil {
		return errAssignmentFactoryRequired
	}

	setReady(ready, false)

	for {
		sessionID, err := registerWithRetry(ctx, conn, id, caps, registerBackoffFloor, registerBackoffMax)
		if err != nil {
			return err
		}

		setReady(ready, true)

		sessionLost, err := runSession(ctx, conn, id, caps, sessionID, heartbeatInterval, ready, newAssignmentServer)

		setReady(ready, false)

		if err != nil {
			return err
		}

		if !sessionLost {
			return nil
		}

		slog.Warn("control rejected worker session, re-registering", "worker_id", id.WorkerID, "session_id", sessionID)
	}
}
