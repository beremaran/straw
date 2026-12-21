package control

import (
	"encoding/json"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

func (s *AdminService) activate(snapshot config.Snapshot) {
	s.activationMu.Lock()
	defer s.activationMu.Unlock()

	s.cache.Replace(snapshot)
	s.workers.ApplySnapshot(snapshot)
	s.publishCurrent()
}

func (s *AdminService) activateIfNewer(snapshot config.Snapshot) {
	s.activationMu.Lock()
	defer s.activationMu.Unlock()

	if snapshot.ConfigVersion <= s.cache.Version() {
		return
	}

	s.cache.Replace(snapshot)
	s.workers.ApplySnapshot(snapshot)
	s.publishCurrent()
}

func (s *AdminService) publishCurrent() {
	if s.publisher == nil {
		return
	}

	snapshot := s.cache.Snapshot()

	controlRaw, err := json.Marshal(snapshot)
	if err == nil {
		_ = s.publisher.Publish(runtimeConfigInvalidationSubject, controlRaw)
	}

	workerSnapshot := &strawpb.RuntimeConfigSnapshot{ConfigVersion: snapshot.ConfigVersion}
	for _, setting := range snapshot.WorkerSettings {
		workerSnapshot.WorkerSettings = append(workerSnapshot.WorkerSettings, &strawpb.RuntimeWorkerSetting{
			WorkerId: setting.WorkerID, Enabled: setting.Enabled, Draining: setting.Draining,
		})
	}

	workerRaw, err := protojson.Marshal(workerSnapshot)
	if err == nil {
		_ = s.publisher.Publish(RuntimeSnapshotSubject, workerRaw)
	}
}
