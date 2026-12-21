package egressproto

import "time"

const (
	ProtocolMajor uint32 = 1
	ProtocolMinor uint32 = 2
)

const (
	FrameIdleTimeout       = 15 * time.Second
	ResponseFrameDataBytes = 32 << 10
)

const RawTunnelEstablishedStatus uint32 = 200
