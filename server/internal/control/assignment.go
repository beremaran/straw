package control

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func dispatchFrameHandler(ctx context.Context, frames chan<- *strawpb.StreamFrame, protocolMinor uint32) nats.MsgHandler {
	return func(msg *nats.Msg) {
		select {
		case frames <- decodeDispatchFrame(msg.Data, protocolMinor):
		case <-ctx.Done():
		}
	}
}

func (d *DefaultRequestDispatcher) subscribeDispatchFrames(ctx context.Context, subject string, protocolMinor uint32) (chan *strawpb.StreamFrame, func(), error) {
	frames := make(chan *strawpb.StreamFrame, defaultRequestFrameBuffer)
	framesCtx, cancelFrames := context.WithCancel(ctx)

	sub, err := d.opts.NATS.Subscribe(subject, dispatchFrameHandler(framesCtx, frames, protocolMinor))
	if err != nil {
		cancelFrames()

		return nil, nil, fmt.Errorf("subscribe to dispatch stream: %w", err)
	}

	cleanup := func() {
		cancelFrames()

		_ = sub.Unsubscribe()
	}

	return frames, cleanup, nil
}

type routeExecution struct {
	policy        *DestinationPolicyResult
	upstreamProxy *strawpb.UpstreamProxyInstruction
}

func (d *DefaultRequestDispatcher) resolveRouteExecution(in DispatchInput, snapshot *cachedSnapshot, route RouteOutcome, rawTunnel bool) (routeExecution, *PipelineError) {
	requestedFingerprint := in.Request.Fingerprint
	if rawTunnel {
		requestedFingerprint = ""
	}

	policy, verr := ResolveDestinationPolicy(DestinationPolicyRequest{
		Snapshot:                    snapshot.config,
		compiledDeny:                &snapshot.deny,
		injectionOperations:         snapshot.injectionOperations,
		normalizedTargetHost:        in.Request.URL.Hostname(),
		TargetURL:                   in.Request.URL,
		RequestedFingerprintProfile: requestedFingerprint,
		MaxInjectedHeaderBytes:      d.opts.MaxFrameDataBytes,
		UpstreamProxyEnabled:        route.UpstreamProxyID != "",
		UpstreamProxyTrusted:        route.TrustedRemoteResolution,
	})
	if verr != nil {
		return routeExecution{}, validationPipelineError(verr)
	}

	execution := routeExecution{policy: policy}
	if rawTunnel {
		policy.InjectionOperations = nil
		policy.FingerprintProfile = ""
	}

	if route.UpstreamProxyID != "" {
		execution.upstreamProxy = &strawpb.UpstreamProxyInstruction{
			UpstreamProxyId:   route.UpstreamProxyID,
			ProviderSessionId: deriveProviderSessionID(in.Identity.DeploymentID, route, in.Request.Routing.Country, in.Request.Routing.Region, in.Request.Routing.IPType, in.Request.Routing.StickySessionID),
			Country:           in.Request.Routing.Country,
			Region:            in.Request.Routing.Region,
			IpType:            in.Request.Routing.IPType,
		}
	}

	return execution, nil
}

type attemptOutcome struct {
	result       dispatchResult
	assignmentMs int64
	perr         *PipelineError
	committed    bool
	route        RouteOutcome
}

type attemptStream struct {
	c2eSubject string
	frames     <-chan *strawpb.StreamFrame
}

func (d *DefaultRequestDispatcher) executeAttemptOrFallback(ctx context.Context, in DispatchInput, route RouteOutcome, snapshot *cachedSnapshot, deadline time.Time, streamer responseStreamer) attemptOutcome {
	execution, perr := d.resolveRouteExecution(in, snapshot, route, streamer.rawTunnel())
	if perr != nil {
		return attemptOutcome{perr: perr, route: route}
	}

	outcome := d.executeAttempt(ctx, in, route, execution, snapshot.config.ConfigVersion, deadline, streamer)
	if outcome.perr == nil || outcome.committed || !canFallbackBeforeRequestStart(outcome.perr.Code) {
		return outcome
	}

	routeFailure(d.opts.Workers, outcome.route.WorkerID)

	fallback := d.routeWithWorkers(in, snapshot, excludeWorkers{base: d.opts.Workers, workerID: outcome.route.WorkerID})
	if !fallback.OK {
		return outcome
	}

	fallbackExecution, perr := d.resolveRouteExecution(in, snapshot, fallback, streamer.rawTunnel())
	if perr != nil {
		outcome.perr = perr
		outcome.route = fallback

		return outcome
	}

	fallbackOutcome := d.executeAttempt(ctx, in, fallback, fallbackExecution, snapshot.config.ConfigVersion, deadline, streamer)
	fallbackOutcome.assignmentMs += outcome.assignmentMs

	return fallbackOutcome
}

type excludeWorkers struct {
	base     CandidateSource
	workerID string
}

func (e excludeWorkers) CandidatesForPool(deploymentID, poolID string) []PoolCandidate {
	candidates := e.base.CandidatesForPool(deploymentID, poolID)

	out := make([]PoolCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.WorkerID != e.workerID {
			out = append(out, candidate)
		}
	}

	return out
}

// poolPoliciesFromSnapshot converts the deployment snapshot's executor pools
// into the flat list StaticPoolPolicyProvider expects.
func poolPoliciesFromSnapshot(deploymentID string, pools []config.ExecutorPool) []PoolPolicy {
	out := make([]PoolPolicy, 0, len(pools))
	for _, p := range pools {
		policy := PoolPolicy{
			DeploymentID:         deploymentID,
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

// executeAttempt runs one assignment-and-stream attempt and records its duration.
func (d *DefaultRequestDispatcher) executeAttempt(ctx context.Context, in DispatchInput, route RouteOutcome, execution routeExecution, configVersion uint64, deadline time.Time, streamer responseStreamer) attemptOutcome {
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

	assign := d.assignRequest(in, route, configVersion, deadline)

	ack, perr := d.requestAssign(route.AssignSubject, in, assign, route.ProtocolMinor, deadline)
	if perr != nil {
		outcome.perr = perr
		outcome.assignmentMs = millisSince(assignmentStarted, time.Now())

		return outcome
	}

	if ack.GetCode() != strawpb.AssignAckCode_ASSIGN_ACK_ACCEPTED {
		outcome.perr = assignRejectError(ack.GetCode())
		outcome.assignmentMs = millisSince(assignmentStarted, time.Now())

		return outcome
	}

	assignmentMs := millisSince(assignmentStarted, time.Now())
	outcome.assignmentMs = assignmentMs

	nextSeq, err := d.sendRequestStart(ctx, stream.c2eSubject, in, route, execution, configVersion, deadline)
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
	if d.opts.NATS == nil {
		return attemptStream{}, nil, &PipelineError{Code: TransportUnavailable}
	}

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

func (d *DefaultRequestDispatcher) requestAssign(subject string, in DispatchInput, assign *strawpb.AssignRequest, protocolMinor uint32, deadline time.Time) (*strawpb.AssignAck, *PipelineError) {
	env := &strawpb.Envelope{
		RequestId:      in.RequestID,
		DeploymentId:   in.Identity.DeploymentID,
		DeadlineUnixMs: deadline.UnixMilli(),
		ProtocolMajor:  ProtocolMajor,
		ProtocolMinor:  protocolMinor,
		Attempt:        defaultRequestAttempt,
		Payload:        &strawpb.Envelope_AssignRequest{AssignRequest: assign},
	}

	raw, err := sdkegress.MarshalEnvelope(env)
	if err != nil {
		return nil, &PipelineError{Code: ControlInternalError}
	}

	timeout := time.Until(ackDeadline(time.Now(), defaultAssignmentAckTimeout, deadline))
	if timeout <= 0 {
		return nil, &PipelineError{Code: AssignmentTimeout, TimeoutType: timeoutTypeTotalDeadline}
	}

	natsStarted := time.Now()
	msg, err := d.opts.NATS.Request(subject, raw, timeout)
	d.opts.Metrics.ObserveNATSRequest(time.Since(natsStarted))

	if err != nil {
		if errors.Is(err, nats.ErrTimeout) {
			timeoutType := timeoutTypeAssignment
			if !time.Now().Before(deadline) {
				timeoutType = timeoutTypeTotalDeadline
			}

			d.opts.Metrics.IncNATSError(errorCodeLabel(AssignmentTimeout))

			return nil, &PipelineError{Code: AssignmentTimeout, TimeoutType: timeoutType}
		}

		d.opts.Metrics.IncNATSError(errorCodeLabel(TransportUnavailable))

		return nil, &PipelineError{Code: TransportUnavailable}
	}

	reply, err := sdkegress.UnmarshalEnvelope(msg.Data)
	if err != nil || reply.GetAssignAck() == nil || reply.GetProtocolMajor() != ProtocolMajor || !dispatchEnvelopeMinorCompatible(reply.GetProtocolMinor(), protocolMinor) {
		d.opts.Metrics.IncNATSError(errorCodeLabel(ProtocolError))

		return nil, &PipelineError{Code: ProtocolError}
	}

	return reply.GetAssignAck(), nil
}

// sendRequestStart publishes RequestStart and either a receipt reference or
// inline body DataFrames on the c2e
// subject and returns the next c2e stream_seq (i.e. the seq a subsequent
// CancelFrame should use).
func (d *DefaultRequestDispatcher) sendRequestStart(_ context.Context, subject string, in DispatchInput, route RouteOutcome, execution routeExecution, configVersion uint64, deadline time.Time) (uint64, error) {
	start := &strawpb.RequestStart{
		Mode:                   requestMode(in.Request),
		Method:                 in.Request.Method,
		Url:                    in.Request.URL.String(),
		Headers:                headersToProto(in.Request.Headers),
		SelectedRouteId:        route.RuleID,
		SelectedPoolId:         route.PoolID,
		DeadlineUnixMs:         deadline.UnixMilli(),
		Replayable:             in.Request.Replayable,
		PayloadCaptureDecision: strawpb.PayloadCaptureDecision_PAYLOAD_CAPTURE_DECISION_NONE,
		FingerprintInstruction: &strawpb.FingerprintInstruction{ProfileName: wireFingerprint(execution.policy.FingerprintProfile)},
		InjectionOperations:    execution.policy.InjectionOperations,
		RedirectPolicy:         strawpb.RedirectPolicy_REDIRECT_POLICY_NO_FOLLOW,
		DestinationPolicy:      execution.policy.Policy,
		PolicyVersion:          strconv.FormatUint(configVersion, 10),
		UpstreamProxy:          execution.upstreamProxy,
	}

	seq := uint64(1)

	err := d.publishFrame(subject, in, deadline, &strawpb.StreamFrame{
		StreamSeq: seq,
		Attempt:   defaultRequestAttempt,
		Payload:   &strawpb.StreamFrame_RequestStart{RequestStart: start},
	})
	if err != nil {
		return 0, err
	}

	if in.Request.BodyRef != nil {
		seq++

		err = d.publishFrame(subject, in, deadline, &strawpb.StreamFrame{StreamSeq: seq, Attempt: defaultRequestAttempt, Payload: &strawpb.StreamFrame_BodyRef{BodyRef: in.Request.BodyRef}})
		if err != nil {
			return 0, err
		}
	} else if in.Request.BodyReader == nil {
		seq, err = d.sendRequestBody(subject, in, deadline, seq)
		if err != nil {
			return 0, err
		}
	}

	err = d.opts.NATS.Flush()
	if err != nil {
		return 0, fmt.Errorf("flush request stream: %w", err)
	}

	return seq + 1, nil
}
