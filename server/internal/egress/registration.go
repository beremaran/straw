package egress

import (
	"context"
	"net"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

type bodyRefAdapter struct {
	executor *Executor
}

func (a bodyRefAdapter) DownloadBodyRef(ctx context.Context, frame *strawpb.BodyRefFrame) ([]byte, *strawpb.ErrorFrame) {
	body, failure := a.executor.downloadBodyRef(ctx, frame)
	if failure == nil {
		return body, nil
	}

	details := map[string]string{errorFactDetailKey: failure.fact}

	errFrame := &strawpb.ErrorFrame{Code: failure.code, Details: details}
	if failure.timeoutType != strawpb.TimeoutType_TIMEOUT_TYPE_UNSPECIFIED {
		errFrame.TimeoutType = &failure.timeoutType
	}

	return nil, errFrame
}

type tunnelAdapter struct {
	executor *Executor
}

func (a tunnelAdapter) OpenTunnel(ctx context.Context, start *strawpb.RequestStart) (net.Conn, sdkegress.TunnelTarget, *strawpb.ErrorFrame) {
	conn, target, upstreamProxyID, failure := a.executor.openTunnel(ctx, start)
	out := sdkegress.TunnelTarget{Host: target.host, Port: target.port, UpstreamProxyID: upstreamProxyID}

	if failure == nil {
		a.executor.metrics.ObserveTunnel("")

		return conn, out, nil
	}

	a.executor.metrics.ObserveTunnel(errorCodeLabel(failure.code))

	details := map[string]string{errorFactDetailKey: failure.fact}

	errFrame := &strawpb.ErrorFrame{Code: failure.code, Details: details}
	if failure.timeoutType != strawpb.TimeoutType_TIMEOUT_TYPE_UNSPECIFIED {
		errFrame.TimeoutType = &failure.timeoutType
	}

	if failure.upstreamStatus != nil {
		status := *failure.upstreamStatus
		errFrame.UpstreamStatus = &status
	}

	return nil, out, errFrame
}
