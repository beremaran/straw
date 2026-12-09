package control

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

const (
	defaultAssignmentAckTimeout   = 2 * time.Second
	defaultInitialStreamCredit    = 8 << 20
	defaultMaxInflightStreamBytes = 16 << 20
	defaultRequestFrameBuffer     = 32
	defaultRequestAttempt         = uint32(1)
	defaultPayloadCaptureDecision = "none"
	defaultMaxFrameDataBytes      = 1048576

	defaultRequestTimeoutMS    = 60000
	maxTimeoutDurationMs       = uint64((1<<63 - 1) / int64(time.Millisecond))
	responseFrameCheckInterval = 100 * time.Millisecond
	timeoutTypeAssignment      = "assignment_timeout"
	timeoutTypeTotalDeadline   = "total_deadline_timeout"
	timeoutTypeIdle            = "idle_timeout"
)

type RequestDispatcher interface {
	Dispatch(ctx context.Context, in DispatchInput) (SuccessResponse, *PipelineError)
}
type RawResponseDispatcher interface {
	DispatchRaw(ctx context.Context, in DispatchInput, w http.ResponseWriter) (SuccessResponse, *PipelineError, bool)
}
type TunnelDispatcher interface {
	DispatchTunnel(ctx context.Context, in DispatchInput, rw io.ReadWriter) (SuccessResponse, *PipelineError)
}
type DispatchInput struct {
	RequestID string
	Identity  Identity
	Request   *ValidatedRequest

	ProtocolMinor uint32
}
type PipelineError struct {
	Code           ErrorCode
	Message        string
	Details        map[string]string
	RetryAfterMs   int64
	TimeoutType    string
	UpstreamStatus *uint32

	RoutingMs                  int64
	AssignmentMs               int64
	EgressMs                   int64
	TotalMs                    int64
	SelectedFingerprintProfile string
	ExecutedFingerprintProfile string
}
type RequestDispatcherOptions struct {
	ConfigCache                *ConfigCache
	Workers                    CandidateSource
	Sticky                     StickyBackend
	NATS                       *natsx.Connection
	MaxInlineResponseBodyBytes uint64
	MaxFrameDataBytes          uint64
	MaxTimeoutMs               uint64

	InFlight *InFlightRegistry

	Metrics *Metrics

	Receipts *receipt.Service
}
type DefaultRequestDispatcher struct {
	opts   RequestDispatcherOptions
	cursor *roundRobinCursor
}

var errRequestDispatcherDependencies = errors.New("request dispatcher dependencies are required")

func NewDefaultRequestDispatcher(opts RequestDispatcherOptions) (*DefaultRequestDispatcher, error) {
	if missingRequestDispatcherDependencies(opts) {
		return nil, errRequestDispatcherDependencies
	}

	opts = withRequestDispatcherDefaults(opts)

	return &DefaultRequestDispatcher{opts: opts, cursor: newRoundRobinCursor()}, nil
}

func withRequestDispatcherDefaults(opts RequestDispatcherOptions) RequestDispatcherOptions {
	if opts.MaxFrameDataBytes == 0 {
		opts.MaxFrameDataBytes = defaultMaxFrameDataBytes
	}

	if opts.Sticky == nil {
		opts.Sticky = NewStickyStore(time.Now)
	}

	return opts
}

func missingRequestDispatcherDependencies(opts RequestDispatcherOptions) bool {
	return opts.ConfigCache == nil || opts.Workers == nil || opts.NATS == nil || opts.InFlight == nil || opts.Metrics == nil
}

func (d *DefaultRequestDispatcher) route(ctx context.Context, in DispatchInput, snapshot *cachedSnapshot) RouteOutcome {
	return d.routeWithWorkers(ctx, in, snapshot, d.opts.Workers)
}

func (d *DefaultRequestDispatcher) routeWithWorkers(ctx context.Context, in DispatchInput, snapshot *cachedSnapshot, workers CandidateSource) RouteOutcome {
	router := NewRouter(
		snapshot,
		snapshot,
		workers,
		d.opts.Sticky,
		d.cursor,
		time.Now,
	)

	return router.Evaluate(ctx, RouteRequest{
		Tags:               in.Request.Routing.Tags,
		Country:            in.Request.Routing.Country,
		Region:             in.Request.Routing.Region,
		IPType:             in.Request.Routing.IPType,
		IngressType:        in.Request.IngressType,
		TargetHost:         in.Request.URL.Hostname(),
		StickySessionID:    in.Request.Routing.StickySessionID,
		FingerprintProfile: in.Request.Fingerprint,
	})
}
