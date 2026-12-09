package control

import (
	"context"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func poolPoliciesFromSnapshot(pools []config.ExecutorPool) []PoolPolicy {
	out := make([]PoolPolicy, 0, len(pools))
	for _, p := range pools {
		policy := PoolPolicy{
			PoolID:               p.ID,
			Enabled:              p.Enabled,
			ExecutorType:         p.ExecutorType,
			Tags:                 append([]string(nil), p.Tags...),
			AllowDegradedWorkers: p.AllowDegradedWorkers,
			AllowedCountries:     p.AllowedCountries,
			AllowedRegions:       p.AllowedRegions,
			AllowedIPTypes:       p.AllowedIPTypes,
		}
		if p.UpstreamProxy != nil {
			policy.UpstreamProxyID = p.UpstreamProxy.ID
			policy.TrustedRemoteResolution = p.UpstreamProxy.TrustedRemoteResolution
		}

		out = append(out, policy)
	}

	return out
}

func (d *DefaultRequestDispatcher) executeAttempt(ctx context.Context, in DispatchInput, route RouteOutcome, execution routeExecution, deadline time.Time, streamer responseStreamer) attemptOutcome {
	assignmentStarted := time.Now()
	outcome := attemptOutcome{route: route}

	defer func() {
		d.opts.Metrics.ObserveAssignment(time.Duration(outcome.assignmentMs) * time.Millisecond)
	}()

	in.ProtocolMinor = route.ProtocolMinor

	stream, cleanup, perr := d.setupAttemptStream(ctx, in, route)
	if perr != nil {
		outcome.perr = perr

		return outcome
	}

	defer cleanup()

	assign := d.assignRequest(in)

	ack, perr := d.requestAssign(route.AssignSubject, in, assign, route.ProtocolMinor, deadline)
	if perr != nil {
		outcome.perr = perr
		outcome.assignmentMs = millisSince(assignmentStarted, time.Now())

		return outcome
	}

	if ack.GetCode() != strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED {
		outcome.perr = assignRejectError(ack.GetCode())
		outcome.assignmentMs = millisSince(assignmentStarted, time.Now())

		return outcome
	}

	assignmentMs := millisSince(assignmentStarted, time.Now())
	outcome.assignmentMs = assignmentMs

	nextSeq, err := d.sendRequestStart(ctx, stream.c2eSubject, in, route, execution, deadline)
	if err != nil {
		outcome.perr = requestStreamPipelineError(err)

		return outcome
	}

	upload := d.startStreamingRequestBody(ctx, stream.c2eSubject, in, deadline, nextSeq)
	result, perr, committed := streamer.stream(ctx, d, stream.frames, route, deadline, stream.c2eSubject, in, nextSeq, upload)
	outcome.result = result
	outcome.perr = perr
	outcome.committed = committed

	return outcome
}

func (d *DefaultRequestDispatcher) setupAttemptStream(ctx context.Context, in DispatchInput, route RouteOutcome) (attemptStream, func(), *PipelineError) {
	c2eSubject, err := sdkegress.StreamSubject(in.RequestID, route.WorkerID, route.SessionID, sdkegress.DirectionControlToExecutor)
	if err != nil {
		return attemptStream{}, nil, &PipelineError{Code: ControlInternalError}
	}

	e2cSubject, err := sdkegress.StreamSubject(in.RequestID, route.WorkerID, route.SessionID, sdkegress.DirectionExecutorToControl)
	if err != nil {
		return attemptStream{}, nil, &PipelineError{Code: ControlInternalError}
	}

	frames, cleanup, err := d.subscribeDispatchFrames(ctx, e2cSubject, route.ProtocolMinor)
	if err != nil {
		return attemptStream{}, nil, &PipelineError{Code: TransportUnavailable}
	}

	err = d.opts.NATS.Flush()
	if err != nil {
		cleanup()

		return attemptStream{}, nil, &PipelineError{Code: TransportUnavailable}
	}

	return attemptStream{c2eSubject: c2eSubject, frames: frames}, cleanup, nil
}
