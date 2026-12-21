package control

import (
	"fmt"
	"maps"
	"slices"

	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/encoding/protojson"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

func (s *AdminService) Update(expectedRevision uint64, snapshot config.Snapshot, actor string, action ConfigAction) (ConfigRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, err := s.store.Current()
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("read current configuration for update: %w", err)
	}

	if current.Revision != expectedRevision {
		return ConfigRecord{}, ErrConfigConflict
	}

	snapshot.ConfigVersion = current.Snapshot.ConfigVersion + 1

	prepared, err := prepareRuntimeSnapshot(snapshot)
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("validate runtime configuration update: %w", err)
	}

	if actor == "" {
		actor = "admin"
	}

	if action.Kind == "" {
		action = ConfigAction{Kind: ConfigActionUpdate}
	}

	_, actionErr := action.value()
	if actionErr != nil {
		return ConfigRecord{}, actionErr
	}

	record, err := s.store.Save(expectedRevision, ConfigRecord{Snapshot: prepared, Actor: actor, Action: action})
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("save runtime configuration update: %w", err)
	}

	s.activateIfNewer(prepared)

	return record, nil
}

func (s *AdminService) Rollback(expectedRevision, targetVersion uint64, actor string) (ConfigRecord, error) {
	history, err := s.store.History()
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("read runtime configuration history: %w", err)
	}

	for _, record := range history {
		if record.Snapshot.ConfigVersion == targetVersion {
			return s.Update(expectedRevision, record.Snapshot, actor, ConfigAction{Kind: ConfigActionRollback, ConfigVersion: targetVersion})
		}
	}

	return ConfigRecord{}, fmt.Errorf("%w: %d", errConfigVersionNotFound, targetVersion)
}

func (s *AdminService) SetWorker(expectedRevision uint64, workerID string, action WorkerAction, actor string) (ConfigRecord, error) {
	if workerID == "" {
		return ConfigRecord{}, errWorkerIDRequired
	}

	current, err := s.store.Current()
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("read current runtime configuration: %w", err)
	}

	setting := config.WorkerSetting{WorkerID: workerID, Enabled: true}
	settings := slices.Clone(current.Snapshot.WorkerSettings)

	index := slices.IndexFunc(settings, func(candidate config.WorkerSetting) bool {
		return candidate.WorkerID == workerID
	})
	if index >= 0 {
		setting = settings[index]
	}

	err = applyWorkerAction(&setting, action)
	if err != nil {
		return ConfigRecord{}, err
	}

	if index >= 0 {
		settings[index] = setting
	} else {
		settings = append(settings, setting)
	}

	current.Snapshot.WorkerSettings = settings

	return s.Update(expectedRevision, current.Snapshot, actor, ConfigAction{Kind: ConfigActionWorker, WorkerAction: action, WorkerID: workerID})
}

func (s *AdminService) Rollout() RolloutStatus {
	snapshot := s.cache.Snapshot()
	workers := s.workers.Workers()

	s.mu.Lock()

	acked := make(map[string]uint64, len(s.acked))
	maps.Copy(acked, s.acked)
	s.mu.Unlock()

	out := RolloutStatus{ConfigVersion: snapshot.ConfigVersion, Control: RolloutApplied, Workers: make([]WorkerRollout, 0, len(workers))}
	for _, worker := range workers {
		status := RolloutPending
		if acked[worker.WorkerID] == snapshot.ConfigVersion {
			status = RolloutApplied
		}

		if status != RolloutApplied {
			out.Control = RolloutPending
		}

		out.Workers = append(out.Workers, WorkerRollout{WorkerID: worker.WorkerID, Status: status})
	}

	return out
}

func (s *AdminService) SetupRolloutAcks(conn rolloutSubscriber) error {
	_, err := conn.Subscribe(RuntimeSnapshotAckSubject, func(msg *nats.Msg) {
		var ack strawpb.RuntimeConfigAck

		decodeErr := protojson.Unmarshal(msg.Data, &ack)

		if decodeErr != nil || ack.GetWorkerId() == "" || ack.GetAckStatus() != strawpb.RuntimeConfigAckStatus_RUNTIME_CONFIG_ACK_STATUS_APPLIED {
			return
		}

		s.mu.Lock()
		s.acked[ack.GetWorkerId()] = ack.GetConfigVersion()
		s.mu.Unlock()
	})
	if err != nil {
		return fmt.Errorf("subscribe runtime rollout acknowledgements: %w", err)
	}

	err = conn.Flush()
	if err != nil {
		return fmt.Errorf("flush runtime rollout acknowledgement subscription: %w", err)
	}

	return nil
}
