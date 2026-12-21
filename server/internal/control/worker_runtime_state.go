package control

import (
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

type runtimeStateFacts struct {
	disabled     bool
	draining     bool
	hasHeartbeat bool
	health       strawpb.WorkerHealth
	lastSeen     time.Time
	coolingDown  bool
}

func deriveRuntimeState(timings WorkerTimings, facts runtimeStateFacts, now time.Time) WorkerRuntimeState {
	if facts.disabled {
		return RuntimeDisabled
	}

	staleness := now.Sub(facts.lastSeen)
	if staleness > timings.DeadTimeout {
		return RuntimeDead
	}

	if staleness > timings.AvailabilityTimeout {
		return RuntimeUnavailable
	}

	if facts.draining {
		return RuntimeDraining
	}

	if !facts.hasHeartbeat {
		return RuntimeRegistered
	}

	if facts.health != strawpb.WorkerHealth_WORKER_HEALTH_READY {
		return RuntimeRegistered
	}

	if facts.coolingDown {
		return RuntimeCooldown
	}

	if timings.DegradedTimeout > 0 && timings.DegradedTimeout < timings.AvailabilityTimeout && staleness > timings.DegradedTimeout {
		return RuntimeDegraded
	}

	return RuntimeReady
}

func (r *WorkerRegistry) storedRuntimeState(settings map[string]config.WorkerSetting, workerID string, session *workerSession, now time.Time) (WorkerRuntimeState, error) {
	facts := runtimeStateFacts{
		draining:     session.Draining,
		hasHeartbeat: session.HasHeartbeat,
		health:       session.Health,
		lastSeen:     session.lastSeen(),
	}
	if setting, ok := settings[workerID]; ok {
		facts.disabled = !setting.Enabled
		facts.draining = facts.draining || setting.Draining
	}

	state := deriveRuntimeState(r.timings, facts, now)
	if state != RuntimeReady && state != RuntimeDegraded {
		return state, nil
	}

	coolingDown, err := r.store.workerCoolingDown(r.ctx, workerID, session.SessionID)
	if err != nil {
		return state, err
	}

	if coolingDown {
		facts.coolingDown = true
		return deriveRuntimeState(r.timings, facts, now), nil
	}

	return state, nil
}
