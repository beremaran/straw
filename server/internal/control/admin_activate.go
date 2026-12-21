package control

import (
	"encoding/json"
	"log/slog"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

func (s *AdminService) activate(snapshot config.Snapshot) {
	s.activationMu.Lock()
	defer s.activationMu.Unlock()

	if err := s.cache.Replace(snapshot); err != nil {
		slog.Error("reject runtime configuration on activation", "error", err)

		return
	}

	s.workers.ApplySnapshot(snapshot)
	s.publishCurrent()
}

func (s *AdminService) activateIfNewer(snapshot config.Snapshot) {
	s.activationMu.Lock()
	defer s.activationMu.Unlock()

	if snapshot.ConfigVersion <= s.cache.Version() {
		return
	}

	if err := s.cache.Replace(snapshot); err != nil {
		slog.Error("reject runtime configuration on activation", "error", err)

		return
	}

	s.workers.ApplySnapshot(snapshot)
	s.publishCurrent()
}

func (s *AdminService) publishCurrent() {
	if s.publisher == nil {
		return
	}

	snapshot := s.cache.Snapshot()

	controlRaw, err := json.Marshal(snapshot)
	if err != nil {
		s.recordPublishFailure("marshal runtime config failed", runtimeConfigInvalidationSubject, snapshot.ConfigVersion, err)
	} else if err := s.publisher.Publish(runtimeConfigInvalidationSubject, controlRaw); err != nil {
		s.recordPublishFailure("publish runtime config invalidation failed", runtimeConfigInvalidationSubject, snapshot.ConfigVersion, err)
	}

	workerSnapshot := &strawpb.RuntimeConfigSnapshot{ConfigVersion: snapshot.ConfigVersion}
	for _, setting := range snapshot.WorkerSettings {
		workerSnapshot.WorkerSettings = append(workerSnapshot.WorkerSettings, &strawpb.RuntimeWorkerSetting{
			WorkerId: setting.WorkerID, Enabled: setting.Enabled, Draining: setting.Draining,
		})
	}

	workerRaw, err := protojson.Marshal(workerSnapshot)
	if err != nil {
		s.recordPublishFailure("marshal worker snapshot failed", RuntimeSnapshotSubject, snapshot.ConfigVersion, err)
	} else if err := s.publisher.Publish(RuntimeSnapshotSubject, workerRaw); err != nil {
		s.recordPublishFailure("publish worker snapshot failed", RuntimeSnapshotSubject, snapshot.ConfigVersion, err)
	}
}

func (s *AdminService) recordPublishFailure(message, subject string, configVersion uint64, err error) {
	s.publishFailures.Add(1)
	slog.Error(message, "subject", subject, "config_version", configVersion, "error", err)
}

func (s *AdminService) PublishFailures() uint64 {
	return s.publishFailures.Load()
}
