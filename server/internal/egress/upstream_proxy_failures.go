package egress

import (
	"context"
	"errors"
	"log/slog"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func (c *upstreamProxyConnector) phaseFailure(ctx context.Context, profileID, fact string, err error) *executionError {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return mapHTTPError(ctx, err)
	}

	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
		return timeoutFailure()
	}

	failure := upstreamProxyFailure(fact)
	logUpstreamProxyFailure(profileID, failure)

	return failure
}

func upstreamProxyInstructionFailure() *executionError {
	return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, upstreamProxyInstructionInvalidFact)
}

func upstreamProxyFailure(fact string) *executionError {
	return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE, fact)
}

func logUpstreamProxyFailure(profileID string, failure *executionError) {
	if failure.upstreamStatus == nil {
		slog.Warn("upstream proxy CONNECT failed", "upstream_proxy_id", profileID, "fact", failure.fact)

		return
	}

	slog.Warn("upstream proxy CONNECT failed", "upstream_proxy_id", profileID, "fact", failure.fact, "upstream_status", *failure.upstreamStatus)
}
