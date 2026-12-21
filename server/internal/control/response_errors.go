package control

import (
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func (d *DefaultRequestDispatcher) routeProtocolFailure(route RouteOutcome, message string) *PipelineError {
	d.opts.Workers.RecordFailure(route.WorkerID)

	return &PipelineError{Code: ProtocolError, Message: message}
}

func acceptedResponseFrame(outcome egressproto.FrameOutcome) (bool, bool, *PipelineError) {
	if outcome == egressproto.FrameDuplicate || outcome == egressproto.FrameAfterTerminal {
		return false, false, nil
	}

	if outcome != egressproto.FrameAccepted {
		return false, true, &PipelineError{Code: ProtocolError}
	}

	return true, false, nil
}

func (d *DefaultRequestDispatcher) executorError(route RouteOutcome, frame *strawpb.ErrorFrame) *PipelineError {
	code, violation := ValidateExecutorError(frame.GetCode())
	if violation {
		d.opts.Workers.RecordFailure(route.WorkerID)
	}

	return errorFramePipelineError(code, frame)
}

func (d *DefaultRequestDispatcher) streamLost(route RouteOutcome, code ErrorCode) *PipelineError {
	d.opts.Workers.RecordFailure(route.WorkerID)

	if code == TransportUnavailable {
		d.opts.Metrics.IncNATSError(errorCodeLabel(code))
	}

	return &PipelineError{Code: code}
}

func (d *DefaultRequestDispatcher) natsDisconnected() bool {
	return !d.opts.NATS.IsConnected()
}

func egressMillis(start, end time.Time) int64 {
	if start.IsZero() {
		return 0
	}

	return millisSince(start, end)
}
