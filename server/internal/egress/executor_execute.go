package egress

import (
	"context"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	sdkegress "github.com/beremaran/straw/sdks/go/egress"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func (e *Executor) executeWithDeployment(ctx context.Context, deploymentID string, start *strawpb.RequestStart, body []byte, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	frames := egressproto.NewFrameBuilder()

	target, upstreamProxyID, executedProfile, failure := e.validateExecutionStart(start)
	if failure != nil {
		return []*strawpb.StreamFrame{frames.Error(errorFrameFor(failure))}
	}

	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	err := reqCtx.Err()
	if err != nil {
		return []*strawpb.StreamFrame{frames.Error(errorFrameFor(mapHTTPError(reqCtx, err)))}
	}

	emit := emitOrBatch(frames.OutboundStart(target.host, target.port, executedProfile, upstreamProxyID), send)

	if start.GetFingerprintInstruction().GetProfileName() != "" {
		return e.executeProfiled(reqCtx, target, start, body, frames, emit, send)
	}

	resp, failure := e.doRequestWithRetry(reqCtx, deploymentID, target, start, body)
	if failure != nil {
		return append(emit, frames.Error(errorFrameFor(failure)))
	}

	defer func() { _ = resp.Body.Close() }()

	status, failure := responseStatus(resp.StatusCode)
	if failure != nil {
		return append(emit, frames.Error(errorFrameFor(failure)))
	}

	emit = emitOrAppend(emit, frames.ResponseStart(status, responseHeaders(resp.Header)), send)

	emit, failure = e.streamResponseBody(reqCtx, resp.Body, func() []*strawpb.Header {
		return responseHeaders(resp.Trailer)
	}, frames, emit, send)
	if failure != nil {
		return append(emit, frames.Error(errorFrameFor(failure)))
	}

	return append(emit, frames.End())
}

func (e *Executor) validateExecutionStart(start *strawpb.RequestStart) (target, string, string, *executionError) {
	target, failure := parseTarget(start)
	if failure != nil {
		return target, "", "", failure
	}

	upstreamProxyID, failure := validateUpstreamProxyBinding(start, e.upstreamProxyProfiles, e.upstreamProxyPools)
	if failure != nil {
		return target, upstreamProxyID, "", failure
	}

	failure = validateStart(start, strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP)
	if failure != nil {
		return target, upstreamProxyID, "", failure
	}

	executedProfile, failure := resolveFingerprintInstruction(start.GetFingerprintInstruction().GetProfileName())
	if failure != nil {
		return target, upstreamProxyID, "", failure
	}

	failure = validateHostSuffixPolicy(target.host, start.GetDestinationPolicy())
	if failure != nil {
		return target, upstreamProxyID, executedProfile, failure
	}

	failure = validateRemoteLiteralTarget(start, target)

	return target, upstreamProxyID, executedProfile, failure
}

func (e *Executor) executeProfiled(ctx context.Context, target target, start *strawpb.RequestStart, body []byte, frames *egressproto.FrameBuilder, emit []*strawpb.StreamFrame, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	resp, closeResponse, failure := e.doProfiledRequest(ctx, target, start, body)
	if failure != nil {
		return append(emit, frames.Error(errorFrameFor(failure)))
	}
	defer closeResponse()

	status, failure := responseStatus(resp.statusCode)
	if failure != nil {
		return append(emit, frames.Error(errorFrameFor(failure)))
	}

	emit = emitOrAppend(emit, frames.ResponseStart(status, responseHeaders(resp.header)), send)

	emit, failure = e.streamResponseBody(ctx, resp.body, func() []*strawpb.Header {
		return responseHeaders(resp.trailer)
	}, frames, emit, send)
	if failure != nil {
		return append(emit, frames.Error(errorFrameFor(failure)))
	}

	return append(emit, frames.End())
}

func (e *Executor) downloadBodyRef(ctx context.Context, frame *strawpb.BodyRefFrame) ([]byte, *executionError) {
	resolver := sdkegress.HTTPBodyRefResolver{Client: e.bodyRefHTTPClient, Now: e.now}

	body, failure := resolver.DownloadBodyRef(ctx, frame)
	if failure != nil {
		return nil, executorFailure(failure.GetCode(), failure.GetFact())
	}

	return body, nil
}
