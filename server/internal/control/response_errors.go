package control

import (
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

func (d *DefaultRequestDispatcher) routeProtocolFailure(route RouteOutcome, message string) *PipelineError {
	d.opts.Workers.RecordFailure(route.WorkerID)

	return &PipelineError{Code: ProtocolError, Message: message}
}

func acceptedResponseFrame(outcome sdkegress.FrameOutcome) (bool, bool, *PipelineError) {
	if outcome == sdkegress.FrameDuplicate || outcome == sdkegress.FrameAfterTerminal {
		return false, false, nil
	}

	if outcome != sdkegress.FrameAccepted {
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
