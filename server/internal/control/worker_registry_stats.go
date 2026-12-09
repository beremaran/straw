package control

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"time"

	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

type WorkerRegistryStats struct {
	Sessions               int
	Available              int
	MaxHeartbeatAgeSeconds float64
	ActiveRequests         uint64
	MaxConcurrency         uint64
	AvailableCapacity      uint64
}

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
