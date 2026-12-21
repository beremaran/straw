package egress

import (
	"github.com/beremaran/straw/sdks/go/egressproto"
)

const (
	ProtocolMajor          = egressproto.ProtocolMajor
	ProtocolMinor          = egressproto.ProtocolMinor
	FrameIdleTimeout       = egressproto.FrameIdleTimeout
	ResponseFrameDataBytes = egressproto.ResponseFrameDataBytes
	payloadSafetyMargin    = 64 * 1024
)

var (
	MarshalEnvelope               = egressproto.MarshalEnvelope
	UnmarshalEnvelope             = egressproto.UnmarshalEnvelope
	NewStreamValidator            = egressproto.NewStreamValidator
	NewStreamValidatorWithOptions = egressproto.NewStreamValidatorWithOptions
	ValidateSubjectToken          = egressproto.ValidateSubjectToken
	RegistrationSubject           = egressproto.RegistrationSubject
	HeartbeatSubject              = egressproto.HeartbeatSubject
	ControlInboxPrefix            = egressproto.ControlInboxPrefix
	WorkerInboxPrefix             = egressproto.WorkerInboxPrefix
	AssignmentSubject             = egressproto.AssignmentSubject
	StreamSubject                 = egressproto.StreamSubject
	ValidateAssignRequest         = egressproto.ValidateAssignRequest
)

type (
	StreamDirection        = egressproto.StreamDirection
	FrameOutcome           = egressproto.FrameOutcome
	StreamValidator        = egressproto.StreamValidator
	StreamValidatorOptions = egressproto.StreamValidatorOptions
)

const (
	DirectionControlToExecutor = egressproto.DirectionControlToExecutor
	DirectionExecutorToControl = egressproto.DirectionExecutorToControl
)

const (
	FrameAccepted        = egressproto.FrameAccepted
	FrameDuplicate       = egressproto.FrameDuplicate
	FrameAfterTerminal   = egressproto.FrameAfterTerminal
	FrameSequenceGap     = egressproto.FrameSequenceGap
	FrameOffsetMismatch  = egressproto.FrameOffsetMismatch
	FrameCreditExhausted = egressproto.FrameCreditExhausted
	FrameInvalid         = egressproto.FrameInvalid
)
