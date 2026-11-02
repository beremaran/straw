package control

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
)

const workerNATSInvalidMessage = "invalid_nats_message"

var (
	errSetupConnRequired = errors.New("nats connection is required")
	errSetupRegRequired  = errors.New("worker registry is required")
)

// SetupWorkerDiscoverySubscriptions wires the live NATS worker discovery
// subjects into the registry and flushes the subscriptions before returning.
func SetupWorkerDiscoverySubscriptions(ctx context.Context, conn *natsx.Connection, reg *WorkerRegistry) error {
	if conn == nil {
		return fmt.Errorf("setup worker discovery: %w", errSetupConnRequired)
	}

	if reg == nil {
		return fmt.Errorf("setup worker discovery: %w", errSetupRegRequired)
	}

	var err error

	_, err = conn.QueueSubscribe(sdkegress.RegistrationSubject(), "control", func(msg *nats.Msg) {
		replyWorkerRegister(ctx, reg, msg)
	})
	if err != nil {
		return fmt.Errorf("subscribe register: %w", err)
	}

	_, err = conn.QueueSubscribe(sdkegress.HeartbeatSubject(), "control", func(msg *nats.Msg) {
		replyWorkerHeartbeat(ctx, reg, msg)
	})
	if err != nil {
		return fmt.Errorf("subscribe heartbeat: %w", err)
	}

	err = conn.Flush()
	if err != nil {
		return fmt.Errorf("flush worker discovery subscriptions: %w", err)
	}

	return nil
}

func replyWorkerRegister(ctx context.Context, reg *WorkerRegistry, msg *nats.Msg) {
	ack := &strawpb.RegisterAck{Result: &strawpb.RegisterAck_ErrorMessage{ErrorMessage: workerNATSInvalidMessage}}

	env, err := sdkegress.UnmarshalEnvelope(msg.Data)
	if err == nil {
		handleRegister(ctx, reg, ack, env)
	}

	reply := buildReplyEnvelope(env, &strawpb.Envelope{
		ProtocolMajor: ProtocolMajor,
		Payload:       &strawpb.Envelope_RegisterAck{RegisterAck: ack},
	})

	replyEnvelope(msg, reply)
}

func handleRegister(ctx context.Context, reg *WorkerRegistry, ack *strawpb.RegisterAck, env *strawpb.Envelope) {
	req := env.GetRegisterRequest()
	if req == nil {
		return
	}

	outcome, regErr := registerWithProtocol(ctx, reg, req, env.GetProtocolMajor(), env.GetProtocolMinor())
	if regErr != nil {
		ack.Result = &strawpb.RegisterAck_ErrorMessage{ErrorMessage: ErrorRegistry[ControlInternalError].Code}

		return
	}

	if outcome.OK {
		ack.Result = &strawpb.RegisterAck_Success{Success: &strawpb.RegisterAckSuccess{SessionId: outcome.SessionID}}
	} else {
		ack.Result = &strawpb.RegisterAck_ErrorMessage{ErrorMessage: outcome.Reason}
	}
}

func replyWorkerHeartbeat(ctx context.Context, reg *WorkerRegistry, msg *nats.Msg) {
	ack := &strawpb.HeartbeatAck{Result: &strawpb.HeartbeatAck_ErrorMessage{ErrorMessage: workerNATSInvalidMessage}}

	env, err := sdkegress.UnmarshalEnvelope(msg.Data)
	if err == nil {
		handleHeartbeat(ctx, reg, ack, env)
	}

	reply := buildReplyEnvelope(env, &strawpb.Envelope{
		ProtocolMajor: ProtocolMajor,
		Payload:       &strawpb.Envelope_HeartbeatAck{HeartbeatAck: ack},
	})

	replyEnvelope(msg, reply)
}

func handleHeartbeat(ctx context.Context, reg *WorkerRegistry, ack *strawpb.HeartbeatAck, env *strawpb.Envelope) {
	req := env.GetHeartbeatRequest()
	if req == nil {
		return
	}

	ok, regErr := reg.Heartbeat(ctx, req)
	if regErr != nil {
		ack.Result = &strawpb.HeartbeatAck_ErrorMessage{ErrorMessage: ErrorRegistry[ControlInternalError].Code}

		return
	}

	if ok {
		ack.Result = &strawpb.HeartbeatAck_Success{Success: &strawpb.HeartbeatAckSuccess{}}
	} else {
		ack.Result = &strawpb.HeartbeatAck_ErrorMessage{ErrorMessage: "unknown_worker_session"}
	}
}

func buildReplyEnvelope(env *strawpb.Envelope, reply *strawpb.Envelope) *strawpb.Envelope {
	if env == nil {
		return reply
	}

	reply.RequestId = env.GetRequestId()
	reply.DeploymentId = env.GetDeploymentId()
	reply.TraceId = env.GetTraceId()
	reply.DeadlineUnixMs = env.GetDeadlineUnixMs()
	reply.Attempt = env.GetAttempt()

	reply.TraceContext = append([]byte(nil), env.GetTraceContext()...)
	if env.GetProtocolMinor() != 0 {
		reply.ProtocolMinor = env.GetProtocolMinor()
	}

	return reply
}

func replyEnvelope(msg *nats.Msg, env *strawpb.Envelope) {
	raw, err := sdkegress.MarshalEnvelope(env)
	if err != nil {
		return
	}

	respondErr := msg.Respond(raw)
	if respondErr != nil {
		slog.Debug("respond with envelope failed", "error", respondErr)
	}
}
