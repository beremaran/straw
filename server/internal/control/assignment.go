package control

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
	"github.com/beremaran/straw/server/internal/config"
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
		compiledPolicy:              &snapshot.destinationPolicy,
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
			ProviderSessionId: deriveProviderSessionID(route, in.Request.Routing.Country, in.Request.Routing.Region, in.Request.Routing.IPType, in.Request.Routing.StickySessionID),
			Country:           in.Request.Routing.Country,
			Region:            in.Request.Routing.Region,
			IpType:            in.Request.Routing.IPType,
		}
	}

	return execution, nil
}

func assignmentEnvelope(in DispatchInput, assign *strawpb.AssignRequest, protocolMinor uint32, deadline time.Time) *strawpb.Envelope {
	return &strawpb.Envelope{
		RequestId:      in.RequestID,
		DeploymentId:   config.DefaultDeploymentID,
		TraceId:        in.TraceID,
		DeadlineUnixMs: deadline.UnixMilli(),
		ProtocolMajor:  egressproto.ProtocolMajor,
		ProtocolMinor:  protocolMinor,
		Attempt:        defaultRequestAttempt,
		Payload:        &strawpb.Envelope_AssignRequest{AssignRequest: assign},
	}
}

func (d *DefaultRequestDispatcher) requestAssign(subject string, in DispatchInput, assign *strawpb.AssignRequest, protocolMinor uint32, deadline time.Time) (*strawpb.AssignAck, *PipelineError) {
	env := assignmentEnvelope(in, assign, protocolMinor, deadline)

	raw, err := egressproto.MarshalEnvelope(env)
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

	reply, err := egressproto.UnmarshalEnvelope(msg.Data)
	if err != nil || reply.GetAssignAck() == nil || reply.GetProtocolMajor() != egressproto.ProtocolMajor || !dispatchEnvelopeMinorCompatible(reply.GetProtocolMinor(), protocolMinor) {
		d.opts.Metrics.IncNATSError(errorCodeLabel(ProtocolError))

		return nil, &PipelineError{Code: ProtocolError}
	}

	return reply.GetAssignAck(), nil
}

func (d *DefaultRequestDispatcher) sendRequestStart(_ context.Context, subject string, in DispatchInput, route RouteOutcome, execution routeExecution, deadline time.Time) (uint64, error) {
	headers, err := headersToProto(in.Request.Headers)
	if err != nil {
		return 0, fmt.Errorf("encode request headers: %w", err)
	}

	start := &strawpb.RequestStart{
		Method:                 in.Request.Method,
		Url:                    in.Request.URL.String(),
		Headers:                headers,
		SelectedPoolId:         route.PoolID,
		Replayable:             in.Request.Replayable,
		FingerprintInstruction: &strawpb.FingerprintInstruction{ProfileName: wireFingerprint(execution.policy.FingerprintProfile)},
		InjectionOperations:    execution.policy.InjectionOperations,
		DestinationPolicy:      execution.policy.Policy,
		UpstreamProxy:          execution.upstreamProxy,
	}

	seq := uint64(1)

	err = d.publishFrame(subject, in, deadline, &strawpb.StreamFrame{
		StreamSeq: seq,
		Payload:   &strawpb.StreamFrame_RequestStart{RequestStart: start},
	})
	if err != nil {
		return 0, err
	}

	if in.Request.BodyRef != nil {
		seq++

		err = d.publishFrame(subject, in, deadline, &strawpb.StreamFrame{StreamSeq: seq, Payload: &strawpb.StreamFrame_BodyRef{BodyRef: in.Request.BodyRef}})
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
