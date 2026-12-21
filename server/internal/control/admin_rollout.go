package control

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/beremaran/straw/server/internal/config"
)

func parseRolloutState(value string) (RolloutState, error) {
	state := RolloutState(value)
	switch state {
	case RolloutApplied, RolloutPending:
		return state, nil
	default:
		return "", fmt.Errorf("%w: %q", errInvalidRolloutState, value)
	}
}

func (s *AdminService) SetupConfigInvalidation(conn rolloutSubscriber) error {
	_, err := conn.Subscribe(runtimeConfigInvalidationSubject, func(msg *nats.Msg) {
		var snapshot config.Snapshot
		if json.Unmarshal(msg.Data, &snapshot) != nil {
			return
		}

		prepared, err := config.PrepareInjectionValues(snapshot)
		if err != nil {
			return
		}

		s.activateIfNewer(prepared)
	})
	if err != nil {
		return fmt.Errorf("subscribe runtime configuration invalidation: %w", err)
	}

	err = conn.Flush()
	if err != nil {
		return fmt.Errorf("flush runtime configuration invalidation subscription: %w", err)
	}

	return nil
}

func (s *AdminService) RunRepublisher(ctx context.Context) {
	ticker := time.NewTicker(republishInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.publishCurrent()
		}
	}
}

func applyWorkerAction(setting *config.WorkerSetting, action WorkerAction) error {
	switch action {
	case WorkerActionDrain:
		setting.Draining = true
	case WorkerActionUndrain:
		setting.Draining = false
	case WorkerActionDisable:
		setting.Enabled = false
	case WorkerActionEnable:
		setting.Enabled = true
	default:
		return fmt.Errorf("%w: %q", errWorkerAction, action)
	}

	return nil
}
