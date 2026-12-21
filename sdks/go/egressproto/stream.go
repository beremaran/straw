package egressproto

import (
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

type FrameOutcome int

const (
	FrameAccepted FrameOutcome = iota

	FrameDuplicate

	FrameAfterTerminal

	FrameSequenceGap

	FrameOffsetMismatch

	FrameCreditExhausted

	FrameInvalid
)

func (o FrameOutcome) IsProtocolError() bool {
	return o == FrameSequenceGap || o == FrameOffsetMismatch || o == FrameCreditExhausted || o == FrameInvalid
}

type StreamValidatorOptions struct {
	InitialCredit uint64
	IdleTimeout   time.Duration
	Now           func() time.Time
	AllowBodyRef  bool
}

type StreamValidator struct {
	expectedSeq  uint64
	offset       uint64
	credit       uint64
	terminal     bool
	idleTimeout  time.Duration
	lastActivity time.Time
	now          func() time.Time
	allowBodyRef bool
}

func NewStreamValidator(initialCredit uint64, idleTimeout time.Duration, now func() time.Time) *StreamValidator {
	return NewStreamValidatorWithOptions(StreamValidatorOptions{
		InitialCredit: initialCredit,
		IdleTimeout:   idleTimeout,
		Now:           now,
	})
}

func NewStreamValidatorWithOptions(opts StreamValidatorOptions) *StreamValidator {
	now := opts.Now
	if now == nil {
		now = time.Now
	}

	return &StreamValidator{
		expectedSeq:  1,
		credit:       opts.InitialCredit,
		idleTimeout:  opts.IdleTimeout,
		lastActivity: now(),
		now:          now,
		allowBodyRef: opts.AllowBodyRef,
	}
}

func (v *StreamValidator) GrantCredit(bytes uint64) { v.credit += bytes }

func (v *StreamValidator) Terminated() bool { return v.terminal }

func (v *StreamValidator) ExpectedSeq() uint64 { return v.expectedSeq }

func (v *StreamValidator) RemainingCredit() uint64 { return v.credit }

func (v *StreamValidator) Accept(f *strawpb.StreamFrame) FrameOutcome {
	if outcome := v.validateFrameShell(f); outcome != FrameAccepted {
		return outcome
	}

	seq := f.GetStreamSeq()
	switch {
	case seq < v.expectedSeq:
		return FrameDuplicate
	case seq > v.expectedSeq:
		return FrameSequenceGap
	}

	if _, ok := f.GetPayload().(*strawpb.StreamFrame_BodyRef); ok && !v.allowBodyRef {
		return FrameInvalid
	}

	if outcome := v.acceptData(f.GetData()); outcome != FrameAccepted {
		return outcome
	}

	v.expectedSeq++
	v.lastActivity = v.now()

	if IsTerminalFrame(f) {
		v.terminal = true
	}

	return FrameAccepted
}

func (v *StreamValidator) IdleExpired() bool {
	return v.idleTimeout > 0 && !v.terminal && v.now().Sub(v.lastActivity) >= v.idleTimeout
}

func (v *StreamValidator) validateFrameShell(f *strawpb.StreamFrame) FrameOutcome {
	if f == nil || f.GetPayload() == nil {
		return FrameInvalid
	}

	if v.terminal {
		return FrameAfterTerminal
	}

	if f.GetStreamSeq() == 0 {
		return FrameInvalid
	}

	return FrameAccepted
}

func (v *StreamValidator) acceptData(data *strawpb.DataFrame) FrameOutcome {
	if data == nil {
		return FrameAccepted
	}

	if data.GetOffset() != v.offset {
		return FrameOffsetMismatch
	}

	n := uint64(len(data.GetData()))
	if n > v.credit {
		return FrameCreditExhausted
	}

	v.credit -= n
	v.offset += n

	return FrameAccepted
}

func IsTerminalFrame(f *strawpb.StreamFrame) bool {
	switch f.GetPayload().(type) {
	case *strawpb.StreamFrame_End, *strawpb.StreamFrame_Error, *strawpb.StreamFrame_Cancelled:
		return true
	default:
		return false
	}
}
