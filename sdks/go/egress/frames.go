package egress

import (
	"math"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func applyCancellation(frames []*strawpb.StreamFrame, reason string) []*strawpb.StreamFrame {
	if len(frames) == 0 {
		return frames
	}

	last := frames[len(frames)-1]
	if _, ok := last.GetPayload().(*strawpb.StreamFrame_End); ok {
		return frames
	}

	frames[len(frames)-1] = &strawpb.StreamFrame{
		StreamSeq: last.GetStreamSeq(),
		Payload:   &strawpb.StreamFrame_Cancelled{Cancelled: &strawpb.CancelledFrame{Reason: reason}},
	}

	return frames
}

func (w *Worker) publish(subject string, env *strawpb.Envelope, frames []*strawpb.StreamFrame) {
	for _, frame := range frames {
		out := &strawpb.Envelope{
			RequestId:      env.GetRequestId(),
			DeploymentId:   env.GetDeploymentId(),
			TraceId:        env.GetTraceId(),
			DeadlineUnixMs: env.GetDeadlineUnixMs(),
			ProtocolMajor:  ProtocolMajor,
			ProtocolMinor:  env.GetProtocolMinor(),
			Attempt:        env.GetAttempt(),
			Payload:        &strawpb.Envelope_StreamFrame{StreamFrame: frame},
		}

		raw, err := MarshalEnvelope(out)
		if err != nil {
			return
		}

		err = w.conn.Publish(subject, raw)
		if err != nil {
			return
		}
	}
}

func decodeStreamFrame(raw []byte, expectedAttempt uint32) *strawpb.StreamFrame {
	env, err := UnmarshalEnvelope(raw)
	if err != nil || env.GetAttempt() != expectedAttempt {
		return nil
	}

	return env.GetStreamFrame()
}

func (w *Worker) reply(msg *nats.Msg, env *strawpb.Envelope, ack *strawpb.AssignAck) {
	reply := assignmentAckEnvelope(env, ack)

	raw, err := MarshalEnvelope(reply)
	if err == nil {
		_ = msg.Respond(raw)
	}
}

func assignmentAckEnvelope(env *strawpb.Envelope, ack *strawpb.AssignAck) *strawpb.Envelope {
	reply := &strawpb.Envelope{ProtocolMajor: ProtocolMajor, Payload: &strawpb.Envelope_AssignAck{AssignAck: ack}}
	if env != nil {
		reply.RequestId = env.GetRequestId()
		reply.DeploymentId = env.GetDeploymentId()
		reply.TraceId = env.GetTraceId()
		reply.DeadlineUnixMs = env.GetDeadlineUnixMs()
		reply.ProtocolMinor = env.GetProtocolMinor()
		reply.Attempt = env.GetAttempt()
	}

	return reply
}

func errorFrame(errFrame *strawpb.ErrorFrame) *strawpb.StreamFrame {
	return &strawpb.StreamFrame{StreamSeq: 1, Payload: &strawpb.StreamFrame_Error{Error: errFrame}}
}

func intFromUint64(n uint64) int {
	if n > math.MaxInt {
		return math.MaxInt
	}

	return int(n)
}

func uint64FromInt(n int) uint64 {
	if n <= 0 {
		return 0
	}

	return uint64(n)
}
