package control

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/fingerprint"
)

const (
	// ProtocolMajor is the Control-to-worker protocol major version.
	ProtocolMajor uint32 = 1
	// ControlSupportedMinor is the highest worker protocol minor Control supports.
	ControlSupportedMinor uint32 = 2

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

// WorkerRuntimeState is the worker's current availability state.
type WorkerRuntimeState string

// Worker runtime states used by routing and metrics.
const (
	RuntimeRegistered  WorkerRuntimeState = "registered"
	RuntimeReady       WorkerRuntimeState = "ready"
	RuntimeDegraded    WorkerRuntimeState = "degraded"
	RuntimeUnavailable WorkerRuntimeState = "unavailable"
	RuntimeDead        WorkerRuntimeState = "dead"
	RuntimeDraining    WorkerRuntimeState = "draining"
	RuntimeCooldown    WorkerRuntimeState = "cooldown"
	RuntimeUnhealthy   WorkerRuntimeState = "unhealthy"
	RuntimeDisabled    WorkerRuntimeState = "disabled"
)

// WorkerTimings controls liveness and failure cooldown thresholds.
type WorkerTimings struct {
	AvailabilityTimeout  time.Duration
	DeadTimeout          time.Duration
	CooldownFailureCount int
	CooldownWindow       time.Duration
	CooldownDuration     time.Duration
}

// DefaultWorkerTimings returns conservative local worker thresholds.
func DefaultWorkerTimings() WorkerTimings {
	return WorkerTimings{
		AvailabilityTimeout:  workerAvailabilityTimeout,
		DeadTimeout:          workerDeadTimeout,
		CooldownFailureCount: workerCooldownFailureCount,
		CooldownWindow:       workerCooldownWindow,
		CooldownDuration:     workerCooldownDuration,
	}
}

// RegisterOutcome is returned to a worker registration request.
type RegisterOutcome struct {
	OK        bool
	SessionID string
	Reason    string
}

// AllowedPool identifies one worker pool.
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
	failures                     []time.Time
	cooldownUntil                time.Time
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

// WorkerRegistry exposes worker sessions from its configured store.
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

// NewDeploymentWorkerRegistry creates the in-process worker registry.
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

// NewSharedWorkerRegistry creates a registry whose ephemeral worker sessions,
// heartbeats, capacity and cooldowns are visible to every Control instance.
func NewSharedWorkerRegistry(ctx context.Context, timings WorkerTimings, now func() time.Time, store workerStore, ttl time.Duration) *WorkerRegistry {
	r := NewDeploymentWorkerRegistry(timings, now)
	r.store, r.storeTTL = store, ttl
	r.ctx = ctx

	return r
}

// Register creates or replaces one worker session.
func (r *WorkerRegistry) Register(ctx context.Context, req *strawpb.RegisterRequest) (RegisterOutcome, error) {
	return registerWithProtocol(ctx, r, req, ProtocolMajor, ControlSupportedMinor)
}

func registerWithProtocol(ctx context.Context, r *WorkerRegistry, req *strawpb.RegisterRequest, protocolMajor, protocolMinor uint32) (RegisterOutcome, error) {
	if req == nil || !validWorkerID(req.GetWorkerId()) {
		return RegisterOutcome{Reason: rejectInvalidWorkerID}, nil
	}

	if protocolMajor != ProtocolMajor || protocolMinor > ControlSupportedMinor {
		return RegisterOutcome{Reason: rejectIncompatibleProto}, nil
	}

	ingressModes, reason := validateRegistrationCapabilities(req, protocolMinor)
	if reason != "" {
		return RegisterOutcome{Reason: reason}, nil
	}

	sessionID, err := newWorkerSessionID()
	if err != nil {
		return RegisterOutcome{}, err
	}

	r.mu.Lock()
	pools, poolReason := deploymentPools(req.GetAllowedPools(), r.pools, protocolMinor)

	r.mu.Unlock()

	if poolReason != "" {
		return RegisterOutcome{Reason: poolReason}, nil
	}

	session := &workerSession{
		SessionID: sessionID, ExecutorType: errorCategoryEgress,
		SupportedProtocolMinor: protocolMinor, ProtocolMinor: min(ControlSupportedMinor, protocolMinor),
		Pools: pools, Tags: append([]string(nil), req.GetTags()...), Countries: append([]string(nil), req.GetCountries()...),
		Regions: append([]string(nil), req.GetRegions()...), IPTypes: append([]string(nil), req.GetIpTypes()...),
		IngressModes:                 ingressModes,
		SupportedFingerprintProfiles: append([]string(nil), req.GetSupportedFingerprintProfiles()...),
		MaxConcurrency:               req.GetMaxConcurrency(), Health: strawpb.WorkerHealth_WORKER_HEALTH_READY,
		Draining: req.GetInitialDraining(), RegisteredAt: r.now(),
	}

	err = r.store.putWorker(ctx, req.GetWorkerId(), *session, r.storeTTL)
	if err != nil {
		return RegisterOutcome{}, fmt.Errorf("store worker session: %w", err)
	}

	return RegisterOutcome{OK: true, SessionID: sessionID}, nil
}

func validateRegistrationCapabilities(req *strawpb.RegisterRequest, protocolMinor uint32) ([]string, string) {
	if req.GetExecutorType() != strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS {
		return nil, rejectCapabilityScope
	}

	ingressModes, ok := ingressModeNames(req.GetSupportedIngressModes())
	if !ok {
		return nil, rejectCapabilityScope
	}

	if reason := rejectFingerprintProfileCapabilities(req, protocolMinor); reason != "" {
		return nil, reason
	}

	return ingressModes, ""
}

func ingressModeNames(values []strawpb.IngressMode) ([]string, bool) {
	modes := make([]string, 0, len(values))
	for _, value := range values {
		switch value {
		case strawpb.IngressMode_INGRESS_MODE_REST:
			modes = append(modes, IngressTypeREST)
		case strawpb.IngressMode_INGRESS_MODE_HTTP_PROXY:
			modes = append(modes, IngressTypeHTTPProxy)
		case strawpb.IngressMode_INGRESS_MODE_CONNECT:
			modes = append(modes, IngressTypeConnect)
		case strawpb.IngressMode_INGRESS_MODE_UNSPECIFIED:
			return nil, false
		default:
			return nil, false
		}
	}

	return modes, true
}

func rejectFingerprintProfileCapabilities(req *strawpb.RegisterRequest, protocolMinor uint32) string {
	profiles := req.GetSupportedFingerprintProfiles()
	if len(profiles) == 0 {
		return ""
	}

	if protocolMinor < 1 || len(profiles) > len(fingerprint.Names()) {
		return rejectCapabilityScope
	}

	seen := make(map[string]struct{}, len(profiles))
	for _, profile := range profiles {
		if !fingerprint.Contains(profile) {
			return rejectCapabilityScope
		}

		if _, duplicate := seen[profile]; duplicate {
			return rejectCapabilityScope
		}

		seen[profile] = struct{}{}
	}

	return ""
}

func deploymentPools(refs []*strawpb.RegisterRequest_PoolRef, configured map[string]config.ExecutorPool, protocolMinor uint32) ([]AllowedPool, string) {
	if len(refs) == 0 {
		refs = []*strawpb.RegisterRequest_PoolRef{{DeploymentId: config.DefaultDeploymentID, PoolId: config.DefaultPoolID}}
	}

	pools := make([]AllowedPool, 0, len(refs))
	seen := make(map[string]struct{}, len(refs))

	for _, ref := range refs {
		_, poolID, ok := deploymentPoolIDs(ref)
		if !ok {
			return nil, rejectInvalidPool
		}

		if _, duplicate := seen[poolID]; duplicate {
			return nil, rejectInvalidPool
		}

		allowed, reason := allowedDeploymentPool(ref, poolID, configured, protocolMinor)
		if reason != "" {
			return nil, reason
		}

		seen[poolID] = struct{}{}

		pools = append(pools, allowed)
	}

	return pools, ""
}

func deploymentPoolIDs(ref *strawpb.RegisterRequest_PoolRef) (string, string, bool) {
	if ref == nil {
		return "", "", false
	}

	deploymentID := ref.GetDeploymentId()
	if deploymentID == "" {
		deploymentID = config.DefaultDeploymentID
	}

	poolID := ref.GetPoolId()
	if poolID == "" {
		poolID = config.DefaultPoolID
	}

	return deploymentID, poolID, deploymentID == config.DefaultDeploymentID
}

func allowedDeploymentPool(ref *strawpb.RegisterRequest_PoolRef, poolID string, configured map[string]config.ExecutorPool, protocolMinor uint32) (AllowedPool, string) {
	pool, ok := configured[poolID]
	if !ok {
		return AllowedPool{}, rejectInvalidPool
	}

	upstreamProxyID := ref.GetUpstreamProxyId()
	if upstreamProxyID != "" && protocolMinor < upstreamProxyProtocolMinor {
		return AllowedPool{}, rejectIncompatibleProto
	}

	if upstreamProxyID != configuredUpstreamProxyID(pool) {
		return AllowedPool{}, rejectInvalidPool
	}

	return AllowedPool{PoolID: poolID, UpstreamProxyID: upstreamProxyID}, ""
}

func configuredUpstreamProxyID(pool config.ExecutorPool) string {
	if pool.UpstreamProxy == nil {
		return ""
	}

	return pool.UpstreamProxy.ID
}

// Heartbeat refreshes one current worker session.
func (r *WorkerRegistry) Heartbeat(ctx context.Context, hb *strawpb.HeartbeatRequest) (bool, error) {
	if hb == nil {
		return false, nil
	}

	session, exists, err := r.store.worker(ctx, hb.GetWorkerId())
	if err != nil {
		return false, fmt.Errorf("read worker session: %w", err)
	}

	if !exists || session.SessionID != hb.GetSessionId() {
		return false, nil
	}

	applyHeartbeat(&session, hb, r.now())

	ok, err := r.store.heartbeatWorker(ctx, hb.GetWorkerId(), hb.GetSessionId(), session, r.storeTTL)
	if err != nil {
		return false, fmt.Errorf("update worker heartbeat: %w", err)
	}

	return ok, nil
}

func applyHeartbeat(session *workerSession, hb *strawpb.HeartbeatRequest, now time.Time) {
	session.HasHeartbeat = true

	session.LastHeartbeat = now
	if _, known := strawpb.WorkerHealth_name[int32(hb.GetHealth())]; known && hb.GetHealth() != strawpb.WorkerHealth_WORKER_HEALTH_UNSPECIFIED {
		session.Health = hb.GetHealth()
	}

	session.ActiveRequests = hb.GetActiveRequests()

	session.AvailableCapacity = hb.GetAvailableCapacity()
	if hb.GetMaxConcurrency() > 0 {
		session.MaxConcurrency = hb.GetMaxConcurrency()
	}

	session.Draining = hb.GetDraining()
}

// RecordFailure contributes to a worker's short cooldown circuit breaker.
func (r *WorkerRegistry) RecordFailure(workerID string) {
	_ = r.store.recordWorkerFailure(r.ctx, workerID, r.timings)
}

// PoolCandidate is a live worker eligible for routing.
type PoolCandidate struct {
	WorkerID                     string
	SessionID                    string
	AssignSubject                string
	ExecutorType                 string
	SupportedProtocolMinor       uint32
	ProtocolMinor                uint32
	UpstreamProxyID              string
	Degraded                     bool
	Tags                         []string
	Countries                    []string
	Regions                      []string
	IPTypes                      []string
	IngressModes                 []string
	SupportedFingerprintProfiles []string
	ActiveRequests               uint32
	MaxConcurrency               uint32
	AvailableCap                 uint32
}

// CandidatesForPool returns live workers advertising the requested pool.
func (r *WorkerRegistry) CandidatesForPool(_ string, poolID string) []PoolCandidate {
	workers, err := r.store.workers(r.ctx)
	if err != nil {
		return nil
	}

	r.mu.Lock()
	settings := make(map[string]config.WorkerSetting, len(r.settings))
	maps.Copy(settings, r.settings)
	r.mu.Unlock()
	now := r.now()

	out := make([]PoolCandidate, 0, len(workers))
	for workerID, session := range workers {
		state, err := r.storedRuntimeState(settings, workerID, &session, now)
		if err != nil {
			continue
		}

		if state != RuntimeReady && state != RuntimeDegraded {
			continue
		}

		pool, ok := sessionPool(&session, poolID)
		if !ok {
			continue
		}

		subject, err := sdkegress.AssignmentSubject(workerID, session.SessionID)
		if err == nil {
			out = append(out, candidateFromSession(workerID, subject, &session, pool, state == RuntimeDegraded))
		}
	}

	return out
}

func candidateFromSession(workerID, subject string, session *workerSession, pool AllowedPool, degraded bool) PoolCandidate {
	return PoolCandidate{
		WorkerID: workerID, SessionID: session.SessionID, AssignSubject: subject, ExecutorType: session.ExecutorType,
		SupportedProtocolMinor: session.SupportedProtocolMinor, ProtocolMinor: session.ProtocolMinor, UpstreamProxyID: pool.UpstreamProxyID,
		Degraded: degraded, Tags: session.Tags, Countries: session.Countries, Regions: session.Regions, IPTypes: session.IPTypes,
		IngressModes: session.IngressModes, SupportedFingerprintProfiles: append([]string(nil), session.SupportedFingerprintProfiles...),
		ActiveRequests: session.ActiveRequests, MaxConcurrency: session.MaxConcurrency, AvailableCap: session.AvailableCapacity,
	}
}

// ApplySnapshot replaces durable worker lifecycle overrides atomically with routing reads.
func (r *WorkerRegistry) ApplySnapshot(snapshot config.Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.settings = make(map[string]config.WorkerSetting, len(snapshot.WorkerSettings))
	for _, setting := range snapshot.WorkerSettings {
		r.settings[setting.WorkerID] = setting
	}

	r.pools = make(map[string]config.ExecutorPool, len(snapshot.ExecutorPools))
	for _, pool := range snapshot.ExecutorPools {
		r.pools[pool.ID] = pool
	}
}

// WorkerInfo is the administrative view of a registered worker.
type WorkerInfo struct {
	WorkerID          string             `json:"worker_id"`
	SessionID         string             `json:"session_id"`
	State             WorkerRuntimeState `json:"state"`
	Enabled           bool               `json:"enabled"`
	Draining          bool               `json:"draining"`
	ExecutorType      string             `json:"executor_type"`
	ActiveRequests    uint32             `json:"active_requests"`
	AvailableCapacity uint32             `json:"available_capacity"`
	MaxConcurrency    uint32             `json:"max_concurrency"`
	LastSeen          time.Time          `json:"last_seen"`
	Pools             []string           `json:"pools"`
}

// Workers returns a stable administrative snapshot of all registered workers.
func (r *WorkerRegistry) Workers() []WorkerInfo {
	workers, err := r.store.workers(r.ctx)
	if err != nil {
		return nil
	}

	r.mu.Lock()
	settings := make(map[string]config.WorkerSetting, len(r.settings))
	maps.Copy(settings, r.settings)
	r.mu.Unlock()
	now := r.now()

	out := make([]WorkerInfo, 0, len(workers))
	for workerID, session := range workers {
		setting, overridden := settings[workerID]

		enabled, draining := true, session.Draining
		if overridden {
			enabled, draining = setting.Enabled, setting.Draining || session.Draining
		}

		pools := make([]string, 0, len(session.Pools))
		for _, pool := range session.Pools {
			pools = append(pools, pool.PoolID)
		}

		state, _ := r.storedRuntimeState(settings, workerID, &session, now)
		out = append(out, WorkerInfo{WorkerID: workerID, SessionID: session.SessionID, State: state, Enabled: enabled, Draining: draining, ExecutorType: session.ExecutorType, ActiveRequests: session.ActiveRequests, AvailableCapacity: session.AvailableCapacity, MaxConcurrency: session.MaxConcurrency, LastSeen: session.lastSeen(), Pools: pools})
	}

	slices.SortFunc(out, func(a, b WorkerInfo) int { return strings.Compare(a.WorkerID, b.WorkerID) })

	return out
}

func sessionPool(session *workerSession, poolID string) (AllowedPool, bool) {
	for _, pool := range session.Pools {
		if pool.PoolID == poolID {
			return pool, true
		}
	}

	return AllowedPool{}, false
}

func runtimeStateForSession(timings WorkerTimings, session *workerSession, now time.Time) WorkerRuntimeState {
	staleness := now.Sub(session.lastSeen())
	if staleness > timings.DeadTimeout {
		return RuntimeDead
	}

	if staleness > timings.AvailabilityTimeout {
		return RuntimeUnavailable
	}

	if !session.HasHeartbeat {
		return RuntimeRegistered
	}

	if session.Draining {
		return RuntimeDraining
	}

	if now.Before(session.cooldownUntil) {
		return RuntimeCooldown
	}

	return healthRuntimeState(session.Health)
}

func healthRuntimeState(health strawpb.WorkerHealth) WorkerRuntimeState {
	switch health {
	case strawpb.WorkerHealth_WORKER_HEALTH_UNSPECIFIED:
		return RuntimeRegistered
	case strawpb.WorkerHealth_WORKER_HEALTH_READY:
		return RuntimeReady
	default:
		return RuntimeRegistered
	}
}

// WorkerRegistryStats is an aggregate metrics snapshot.
type WorkerRegistryStats struct {
	Sessions               int
	Available              int
	MaxHeartbeatAgeSeconds float64
	ActiveRequests         uint64
	MaxConcurrency         uint64
	AvailableCapacity      uint64
}

// Stats returns current aggregate worker counts and capacity.
func (r *WorkerRegistry) Stats() WorkerRegistryStats {
	workers, err := r.store.workers(r.ctx)
	if err != nil {
		return WorkerRegistryStats{}
	}

	r.mu.Lock()
	settings := make(map[string]config.WorkerSetting, len(r.settings))
	maps.Copy(settings, r.settings)
	r.mu.Unlock()
	now := r.now()

	stats := WorkerRegistryStats{Sessions: len(workers)}
	for id, session := range workers {
		state, _ := r.storedRuntimeState(settings, id, &session, now)
		if state == RuntimeReady || state == RuntimeDegraded {
			stats.Available++
		}

		if session.HasHeartbeat {
			stats.MaxHeartbeatAgeSeconds = max(stats.MaxHeartbeatAgeSeconds, now.Sub(session.LastHeartbeat).Seconds())
		}

		stats.ActiveRequests += uint64(session.ActiveRequests)
		stats.MaxConcurrency += uint64(session.MaxConcurrency)
		stats.AvailableCapacity += uint64(session.AvailableCapacity)
	}

	return stats
}

func (r *WorkerRegistry) storedRuntimeState(settings map[string]config.WorkerSetting, workerID string, session *workerSession, now time.Time) (WorkerRuntimeState, error) {
	state := runtimeStateWithSettings(r.timings, settings, workerID, session, now)
	if state != RuntimeReady && state != RuntimeDegraded {
		return state, nil
	}

	coolingDown, err := r.store.workerCoolingDown(r.ctx, workerID, session.SessionID)
	if err != nil {
		return state, err
	}

	if coolingDown {
		return RuntimeCooldown, nil
	}

	return state, nil
}

func runtimeStateWithSettings(timings WorkerTimings, settings map[string]config.WorkerSetting, workerID string, session *workerSession, now time.Time) WorkerRuntimeState {
	if setting, ok := settings[workerID]; ok {
		if !setting.Enabled {
			return RuntimeDisabled
		}

		if setting.Draining {
			return RuntimeDraining
		}
	}

	return runtimeStateForSession(timings, session, now)
}

func newWorkerSessionID() (string, error) {
	raw := make([]byte, randomSessionIDBytes)

	_, err := rand.Read(raw)
	if err != nil {
		return "", fmt.Errorf("generate worker session id: %w", err)
	}

	return hex.EncodeToString(raw), nil
}

func validWorkerID(workerID string) bool {
	return sdkegress.ValidateSubjectToken(workerID) == nil
}
