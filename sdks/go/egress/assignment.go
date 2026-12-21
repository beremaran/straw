package egress

import (
	"errors"
	"time"
)

const (
	idleCheckInterval        = 500 * time.Millisecond
	workerDrainTimeout       = 60 * time.Second
	streamFrameChannelBuffer = 32

	upstreamResetBeforeHeaders = "upstream_reset_before_headers"
)

var errExecutorRequired = errors.New("executor is required")
