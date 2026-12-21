package egressproto

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

var errNilEnvelope = errors.New("marshal envelope: nil")

func MarshalEnvelope(env *strawpb.Envelope) ([]byte, error) {
	if env == nil {
		return nil, errNilEnvelope
	}

	raw, err := proto.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("marshal envelope: %w", err)
	}

	return raw, nil
}

func UnmarshalEnvelope(raw []byte) (*strawpb.Envelope, error) {
	env := &strawpb.Envelope{}

	err := proto.Unmarshal(raw, env)
	if err != nil {
		return nil, fmt.Errorf("unmarshal envelope: %w", err)
	}

	return env, nil
}

func StreamFrameEnvelope(env *strawpb.Envelope, frame *strawpb.StreamFrame) *strawpb.Envelope {
	return &strawpb.Envelope{
		RequestId:      env.GetRequestId(),
		DeploymentId:   env.GetDeploymentId(),
		TraceId:        env.GetTraceId(),
		DeadlineUnixMs: env.GetDeadlineUnixMs(),
		ProtocolMajor:  ProtocolMajor,
		ProtocolMinor:  env.GetProtocolMinor(),
		Attempt:        env.GetAttempt(),
		Payload:        &strawpb.Envelope_StreamFrame{StreamFrame: frame},
	}
}

func AssignmentAckEnvelope(env *strawpb.Envelope, ack *strawpb.AssignAck) *strawpb.Envelope {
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

func DecodeStreamFrame(raw []byte, expectedAttempt uint32) *strawpb.StreamFrame {
	env, err := UnmarshalEnvelope(raw)
	if err != nil || env.GetAttempt() != expectedAttempt {
		return nil
	}

	return env.GetStreamFrame()
}

func ErrorFrame(seq uint64, errFrame *strawpb.ErrorFrame) *strawpb.StreamFrame {
	return &strawpb.StreamFrame{StreamSeq: seq, Payload: &strawpb.StreamFrame_Error{Error: errFrame}}
}
