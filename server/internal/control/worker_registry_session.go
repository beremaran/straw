package control

import (
	"context"
	"fmt"
	"maps"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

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

func (r *WorkerRegistry) RecordFailure(workerID string) {
	_ = r.store.recordWorkerFailure(r.ctx, workerID, r.timings)
}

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

func (r *WorkerRegistry) CandidatesForPool(poolID string) []PoolCandidate {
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
