package egress

import (
	"context"
	"errors"
	"net"
	"slices"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	payloadSafetyMargin = 64 * 1024

	ProtocolMajor uint32 = 1

	ProtocolMinor uint32 = 2
)

var (
	errNilEnvelope                = errors.New("marshal envelope: nil")
	errSubjectTokenRequired       = errors.New("subject token is required")
	errSubjectTokenUnsafe         = errors.New("subject token contains unsafe character")
	errUnsupportedStreamDirection = errors.New("unsupported stream direction")
	errMaxPayloadTooSmall         = errors.New("nats max payload must exceed safety margin")
	errFrameBodyLimitTooLarge     = errors.New("configured frame/body limit exceeds nats max payload")
	errNATSServersRequired        = errors.New("nats servers are required")
	errNATSServerEmpty            = errors.New("nats server is empty")
	errUnsupportedExecutorType    = errors.New("unsupported executor type")
	errUnsupportedIngressMode     = errors.New("unsupported ingress mode")
)

type Executor interface {
	Execute(ctx context.Context, start *strawpb.RequestStart, body []byte, attempt uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame
}
type DeploymentExecutor interface {
	ExecuteWithDeployment(ctx context.Context, deploymentID string, start *strawpb.RequestStart, body []byte, attempt uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame
}
type BodyRefResolver interface {
	DownloadBodyRef(ctx context.Context, frame *strawpb.BodyRefFrame) ([]byte, *strawpb.ErrorFrame)
}
type TunnelOpener interface {
	OpenTunnel(ctx context.Context, start *strawpb.RequestStart) (net.Conn, TunnelTarget, *strawpb.ErrorFrame)
}
type TunnelTarget struct {
	Host            string
	Port            uint32
	UpstreamProxyID string
}
type Identity struct {
	WorkerID     string
	ExecutorType string
}
type Capabilities struct {
	AllowedPools                 []*strawpb.RegisterRequest_PoolRef
	Tags                         []string
	Countries                    []string
	Regions                      []string
	IPTypes                      []string
	SupportedIngressModes        []string
	SupportedFingerprintProfiles []string
	MaxConcurrency               uint32
	InitialDraining              bool
}
type Capacity struct {
	Draining       bool
	ActiveRequests uint32
	MaxConcurrency uint32

	SupportedModes []strawpb.RequestMode
}
type HeartbeatArgs struct {
	Identity          Identity
	SessionID         string
	Health            strawpb.WorkerHealth
	ActiveRequests    uint32
	AvailableCapacity uint32
	MaxConcurrency    uint32
	Draining          bool
}
type StreamDirection string

const (
	DirectionControlToExecutor StreamDirection = "c2e"

	DirectionExecutorToControl StreamDirection = "e2c"
)

func (id Identity) InboxPrefix() (string, error) {
	return WorkerInboxPrefix(id.WorkerID)
}

func (c Capacity) hasCapacity() bool {
	if c.MaxConcurrency == 0 {
		return true
	}

	return c.ActiveRequests < c.MaxConcurrency
}

func (c Capacity) supportsMode(mode strawpb.RequestMode) bool {
	if len(c.SupportedModes) == 0 {
		return true
	}

	return slices.Contains(c.SupportedModes, mode)
}
