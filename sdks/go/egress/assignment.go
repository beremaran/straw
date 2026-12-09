package egress

import (
	"errors"
	"time"
)

const (
	FrameIdleTimeout       = 15 * time.Second
	ResponseFrameDataBytes = 32 << 10
)

const (
	idleCheckInterval        = 500 * time.Millisecond
	workerDrainTimeout       = 60 * time.Second
	streamFrameChannelBuffer = 32
	rawTunnelEstablished     = 200

	upstreamResetBeforeHeaders = "upstream_reset_before_headers"
)

var errExecutorRequired = errors.New("executor is required")
