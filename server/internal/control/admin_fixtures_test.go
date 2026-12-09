package control

import (
	"errors"
	"sync/atomic"
	"testing"

	"github.com/nats-io/nats.go"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

const adminRuntimeTestWorkerID = "runtime-admin-worker"

func adminTestSnapshot() config.Snapshot {
	s := config.NewSnapshot(1)
	s.ExecutorPools = []config.ExecutorPool{{ID: config.DefaultPoolID, ExecutorType: errorCategoryEgress, Enabled: true}}
	s.RoutingRules = []config.RoutingRule{{ID: "default", Enabled: true, TargetPoolID: config.DefaultPoolID}}

	return s
}

type testAdminFixture struct {
	admin    *AdminService
	store    *MemoryConfigStore
	workers  *WorkerRegistry
	inflight *InFlightRegistry
}
type testRolloutSubscriber struct {
	handler nats.MsgHandler
}
type testConfigInvalidationSubscriber struct {
	handler nats.MsgHandler
}
type capturedRuntimeMessages map[string][]byte

func (m capturedRuntimeMessages) Publish(subject string, data []byte) error {
	m[subject] = append([]byte(nil), data...)

	return nil
}

type countingRuntimeConfigStore struct {
	RuntimeConfigStore
	currentCalls atomic.Int32
}

func (s *countingRuntimeConfigStore) Current() (ConfigRecord, error) {
	s.currentCalls.Add(1)

	return s.RuntimeConfigStore.Current()
}

type periodicSnapshotPublisher struct {
	published chan string
}

func (p *periodicSnapshotPublisher) Publish(subject string, _ []byte) error {
	p.published <- subject

	return nil
}

func (s *testRolloutSubscriber) Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error) {
	if subject != RuntimeSnapshotAckSubject {
		return nil, errors.New("unexpected subject")
	}
	s.handler = handler

	return nil, nil
}
func (*testRolloutSubscriber) Flush() error { return nil }
func (s *testConfigInvalidationSubscriber) Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error) {
	if subject != runtimeConfigInvalidationSubject {
		return nil, errors.New("unexpected subject")
	}
	s.handler = handler

	return nil, nil
}
func (*testConfigInvalidationSubscriber) Flush() error { return nil }
func newTestAdmin(t *testing.T) testAdminFixture {
	t.Helper()
	snapshot := adminTestSnapshot()
	store := NewMemoryConfigStore(snapshot)
	workers := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	inflight := NewInFlightRegistry()
	service, err := NewAdminService(store, NewConfigCache(snapshot), workers, inflight, nil)
	if err != nil {
		t.Fatal(err)
	}

	return testAdminFixture{admin: service, store: store, workers: workers, inflight: inflight}
}

type sharedSliceConfigStore struct {
	record ConfigRecord
}

func (s *sharedSliceConfigStore) Current() (ConfigRecord, error) { return s.record, nil }
func (s *sharedSliceConfigStore) Save(expectedRevision uint64, record ConfigRecord) (ConfigRecord, error) {
	if expectedRevision != s.record.Revision {
		return ConfigRecord{}, ErrConfigConflict
	}
	record.Revision = expectedRevision + 1
	s.record = record

	return record, nil
}

func (s *sharedSliceConfigStore) History() ([]ConfigRecord, error) {
	return []ConfigRecord{s.record}, nil
}
