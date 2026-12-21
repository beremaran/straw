package egress

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func (e *Executor) doRequestWithRetry(ctx context.Context, deploymentID string, target target, start *strawpb.RequestStart, body []byte) (*http.Response, *executionError) {
	isReplayable := start.GetReplayable()

	for attemptIdx := range 2 {
		resp, retry, execErr := e.attemptRequest(ctx, deploymentID, target, start, body, attemptIdx, isReplayable)
		if execErr != nil {
			return nil, execErr
		}

		if !retry {
			return resp, nil
		}
	}

	return nil, executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, "max_attempts_exceeded")
}

func (e *Executor) attemptRequest(ctx context.Context, deploymentID string, target target, start *strawpb.RequestStart, body []byte, attemptIdx int, isReplayable bool) (*http.Response, bool, *executionError) {
	tr, client, pooled, key, hasKey := e.httpClient(ctx, deploymentID, target, start)

	req, buildFailure := buildOutboundRequest(ctx, start, body)
	if buildFailure != nil {
		if !pooled {
			tr.CloseIdleConnections()
		}

		return nil, false, buildFailure
	}

	resp, err := client.Do(req.request)
	if err != nil {
		retry, execErr := e.handleDoError(ctx, err, target.host, attemptIdx, isReplayable, pooled, tr, hasKey, key)

		return nil, retry, execErr
	}

	if !pooled {
		defer tr.CloseIdleConnections()
	}

	return resp, false, nil
}

func (e *Executor) handleDoError(ctx context.Context, err error, host string, attemptIdx int, isReplayable bool, pooled bool, tr *http.Transport, hasKey bool, key upstreamPoolKey) (bool, *executionError) {
	if hasKey && e.pool != nil {
		e.pool.evict(key)
	}

	execErr := mapHTTPError(ctx, err)

	if execErr.fact == "http_1_1_required" {
		e.cacheHTTP11Only(host)

		if isReplayable && attemptIdx == 0 {
			if !pooled {
				tr.CloseIdleConnections()
			}

			return true, nil
		}
	}

	if !pooled {
		tr.CloseIdleConnections()
	}

	return false, execErr
}

func (e *Executor) openTunnel(ctx context.Context, start *strawpb.RequestStart) (net.Conn, target, string, *executionError) {
	target, failure := parseTarget(start)
	if failure != nil {
		return nil, target, "", failure
	}

	upstreamProxyID, failure := validateUpstreamProxyBinding(start, e.upstreamProxyProfiles, e.upstreamProxyPools)
	if failure != nil {
		return nil, target, upstreamProxyID, failure
	}

	failure = validateStart(start, strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL)
	if failure != nil {
		return nil, target, "", failure
	}

	failure = validateHostSuffixPolicy(target.host, start.GetDestinationPolicy())
	if failure != nil {
		return nil, target, "", failure
	}

	failure = validateRemoteLiteralTarget(start, target)
	if failure != nil {
		return nil, target, "", failure
	}

	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	if upstreamProxyID != "" {
		conn, proxyFailure := e.upstreamProxy.Open(reqCtx, start.GetUpstreamProxy(), target.host, target.port)
		if proxyFailure != nil {
			return nil, target, upstreamProxyID, proxyFailure
		}

		return conn, target, upstreamProxyID, nil
	}

	conn, err := e.dialValidated(reqCtx, "tcp", net.JoinHostPort(target.host, strconv.FormatUint(uint64(target.port), 10)), start.GetDestinationPolicy())
	if err != nil {
		return nil, target, "", mapHTTPError(reqCtx, err)
	}

	return conn, target, "", nil
}

func (e *Executor) streamResponseBody(ctx context.Context, body io.Reader, trailers func() []*strawpb.Header, frames *egressproto.FrameBuilder, emit []*strawpb.StreamFrame, send func(*strawpb.StreamFrame)) ([]*strawpb.StreamFrame, *executionError) {
	buf := make([]byte, egressproto.ResponseFrameDataBytes)
	offset := uint64(0)

	for {
		n, err := body.Read(buf)
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			emit = emitOrAppend(emit, frames.Data(offset, chunk), send)
			offset += egressproto.Uint64FromInt(n)

			e.metrics.AddResponseBytes(egressproto.Uint64FromInt(n))
		}

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return emit, mapHTTPError(ctx, err)
		}
	}

	if trailers != nil {
		trailerHeaders := trailers()
		if len(trailerHeaders) > 0 {
			emit = emitOrAppend(emit, frames.Trailers(trailerHeaders), send)
		}
	}

	return emit, nil
}
