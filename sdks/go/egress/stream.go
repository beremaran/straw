package egress

import (
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

// FrameOutcome is the result of validating one StreamFrame.
type FrameOutcome int

const (
	// FrameAccepted means the next frame was accepted.
	FrameAccepted FrameOutcome = iota
	// FrameDuplicate means the frame was already accepted.
	FrameDuplicate
	// FrameAfterTerminal means a frame arrived after termination.
	FrameAfterTerminal
	// FrameSequenceGap means the frame sequence skipped a value.
	FrameSequenceGap
	// FrameOffsetMismatch means a data offset did not match accepted bytes.
	FrameOffsetMismatch
	// FrameCreditExhausted means a data frame exceeded granted credit.
	FrameCreditExhausted
	// FrameAttemptMismatch means the frame attempt was not active.
	FrameAttemptMismatch
	// FrameInvalid means the frame was nil or had no valid payload.
	FrameInvalid
)

// IsProtocolError reports whether the outcome is a hard protocol violation.
func (o FrameOutcome) IsProtocolError() bool {
	return o == FrameSequenceGap || o == FrameOffsetMismatch || o == FrameCreditExhausted || o == FrameAttemptMismatch || o == FrameInvalid
}

// StreamValidatorOptions configures a stream validator.
type StreamValidatorOptions struct {
	Attempt       uint32
	InitialCredit uint64
	IdleTimeout   time.Duration
	Now           func() time.Time
	AllowBodyRef  bool
}

// StreamValidator validates ordering, offsets, credit, and terminal rules for one stream direction and attempt.
// Credit applies to DataFrame payload bytes only.
type StreamValidator struct {
	attempt      uint32
	expectedSeq  uint64
	offset       uint64
	credit       uint64
	terminal     bool
	idleTimeout  time.Duration
	lastActivity time.Time
	now          func() time.Time
	allowBodyRef bool
}

// NewStreamValidator builds a validator for the given active attempt.
func NewStreamValidator(attempt uint32, initialCredit uint64, idleTimeout time.Duration, now func() time.Time) *StreamValidator {
	return NewStreamValidatorWithOptions(StreamValidatorOptions{
		Attempt:       attempt,
		InitialCredit: initialCredit,
		IdleTimeout:   idleTimeout,
		Now:           now,
	})
}

// NewStreamValidatorWithOptions builds a validator. AllowBodyRef enables BodyRef frames on prepared receive paths.
func NewStreamValidatorWithOptions(opts StreamValidatorOptions) *StreamValidator {
	now := opts.Now
	if now == nil {
		now = time.Now
	}

	return &StreamValidator{
		attempt:      opts.Attempt,
		expectedSeq:  1,
		credit:       opts.InitialCredit,
		idleTimeout:  opts.IdleTimeout,
		lastActivity: now(),
		now:          now,
		allowBodyRef: opts.AllowBodyRef,
	}
}

// GrantCredit adds data-byte credit for the sender.
func (v *StreamValidator) GrantCredit(bytes uint64) { v.credit += bytes }

// Terminated reports whether a terminal frame has been accepted.
func (v *StreamValidator) Terminated() bool { return v.terminal }

// ExpectedSeq returns the next stream_seq the validator will accept.
func (v *StreamValidator) ExpectedSeq() uint64 { return v.expectedSeq }

// RemainingCredit returns the data-byte credit still available to the sender.
func (v *StreamValidator) RemainingCredit() uint64 { return v.credit }

// Accept validates f and advances stream state only when the frame is accepted.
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

	if isTerminalFrame(f) {
		v.terminal = true
	}

	return FrameAccepted
}

// IdleExpired reports whether the frame idle timeout elapsed. It is never true after termination.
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

	if f.GetAttempt() != v.attempt {
		return FrameAttemptMismatch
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

// isTerminalFrame reports whether f carries a terminal payload.
func isTerminalFrame(f *strawpb.StreamFrame) bool {
	switch f.GetPayload().(type) {
	case *strawpb.StreamFrame_End, *strawpb.StreamFrame_Error, *strawpb.StreamFrame_Cancelled:
		return true
	default:
		return false
	}
}
