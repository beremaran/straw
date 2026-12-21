package control

import (
	"context"
	"sync"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
	"github.com/beremaran/straw/server/internal/config"
)

const (
	workerDegradedTimeout      = 10 * time.Second
	workerAvailabilityTimeout  = 15 * time.Second
	workerDeadTimeout          = 30 * time.Second
	workerCooldownFailureCount = 3
	workerCooldownWindow       = 60 * time.Second
	workerCooldownDuration     = 30 * time.Second
	randomSessionIDBytes       = 16
	upstreamProxyProtocolMinor = 2

	rejectInvalidWorkerID   = "invalid_worker_id"
	rejectIncompatibleProto = "incompatible_protocol"
	rejectCapabilityScope   = "capability_out_of_scope"
	rejectInvalidPool       = "invalid_pool_membership"
)

type WorkerRuntimeState string

const (
	RuntimeRegistered  WorkerRuntimeState = "registered"
	RuntimeReady       WorkerRuntimeState = "ready"
	RuntimeDegraded    WorkerRuntimeState = "degraded"
	RuntimeUnavailable WorkerRuntimeState = "unavailable"
	RuntimeDead        WorkerRuntimeState = "dead"
	RuntimeDraining    WorkerRuntimeState = "draining"
	RuntimeCooldown    WorkerRuntimeState = "cooldown"
	RuntimeDisabled    WorkerRuntimeState = "disabled"
)

type WorkerTimings struct {
	DegradedTimeout      time.Duration
	AvailabilityTimeout  time.Duration
	DeadTimeout          time.Duration
	CooldownFailureCount int
	CooldownWindow       time.Duration
	CooldownDuration     time.Duration
}

func DefaultWorkerTimings() WorkerTimings {
	return WorkerTimings{
		DegradedTimeout:      workerDegradedTimeout,
		AvailabilityTimeout:  workerAvailabilityTimeout,
		DeadTimeout:          workerDeadTimeout,
		CooldownFailureCount: workerCooldownFailureCount,
		CooldownWindow:       workerCooldownWindow,
		CooldownDuration:     workerCooldownDuration,
	}
}

type RegisterOutcome struct {
	OK        bool
	SessionID string
	Reason    string
}
type AllowedPool struct {
	PoolID          string `json:"pool_id"`
	UpstreamProxyID string `json:"upstream_proxy_id,omitempty"`
}
type workerSession struct {
	SessionID                    string               `json:"session_id"`
	ExecutorType                 string               `json:"executor_type"`
	SupportedProtocolMinor       uint32               `json:"supported_protocol_minor,omitempty"`
	ProtocolMinor                uint32               `json:"protocol_minor,omitempty"`
	Pools                        []AllowedPool        `json:"pools"`
	Tags                         []string             `json:"tags,omitempty"`
	Countries                    []string             `json:"countries,omitempty"`
	Regions                      []string             `json:"regions,omitempty"`
	IPTypes                      []string             `json:"ip_types,omitempty"`
	IngressModes                 []string             `json:"ingress_modes,omitempty"`
	SupportedFingerprintProfiles []string             `json:"supported_fingerprint_profiles,omitempty"`
	MaxConcurrency               uint32               `json:"max_concurrency"`
	ActiveRequests               uint32               `json:"active_requests"`
	AvailableCapacity            uint32               `json:"available_capacity"`
	Health                       strawpb.WorkerHealth `json:"health"`
	Draining                     bool                 `json:"draining"`
	RegisteredAt                 time.Time            `json:"registered_at"`
	LastHeartbeat                time.Time            `json:"last_heartbeat"`
	HasHeartbeat                 bool                 `json:"has_heartbeat"`
}
type workerStore interface {
	putWorker(ctx context.Context, workerID string, worker workerSession, ttl time.Duration) error
	worker(ctx context.Context, workerID string) (workerSession, bool, error)
	heartbeatWorker(ctx context.Context, workerID, sessionID string, worker workerSession, ttl time.Duration) (bool, error)
	workers(ctx context.Context) (map[string]workerSession, error)
	recordWorkerFailure(ctx context.Context, workerID string, timings WorkerTimings) error
	workerCoolingDown(ctx context.Context, workerID, sessionID string) (bool, error)
}

func (s *workerSession) lastSeen() time.Time {
	if s.HasHeartbeat {
		return s.LastHeartbeat
	}

	return s.RegisteredAt
}

type WorkerRegistry struct {
	mu       sync.Mutex
	now      func() time.Time
	timings  WorkerTimings
	settings map[string]config.WorkerSetting
	pools    map[string]config.ExecutorPool
	store    workerStore
	storeTTL time.Duration
	ctx      context.Context
}

func NewDeploymentWorkerRegistry(timings WorkerTimings, now func() time.Time) *WorkerRegistry {
	if now == nil {
		now = time.Now
	}

	return &WorkerRegistry{
		now: now, timings: timings, store: newMemoryWorkerStore(now), settings: make(map[string]config.WorkerSetting),
		pools: map[string]config.ExecutorPool{
			config.DefaultPoolID: {ID: config.DefaultPoolID, ExecutorType: errorCategoryEgress, Enabled: true},
		},
	}
}

func NewSharedWorkerRegistry(ctx context.Context, timings WorkerTimings, now func() time.Time, store workerStore, ttl time.Duration) *WorkerRegistry {
	r := NewDeploymentWorkerRegistry(timings, now)
	r.store, r.storeTTL = store, ttl
	r.ctx = ctx

	return r
}

func (r *WorkerRegistry) Register(ctx context.Context, req *strawpb.RegisterRequest) (RegisterOutcome, error) {
	return registerWithProtocol(ctx, r, req, egressproto.ProtocolMajor, egressproto.ProtocolMinor)
}
