package control

import (
	"maps"
	"slices"
	"strings"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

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
