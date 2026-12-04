package control

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/encoding/protojson"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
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

func TestAdminUpdateUsesOptimisticConcurrencyAndKeepsHistory(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	admin := fixture.admin
	current, _ := fixture.store.Current()
	next := current.Snapshot.Clone()
	next.MaxTimeoutMs = 120_000
	updated, err := admin.Update(current.Revision, next, "operator@example", ConfigAction{Kind: ConfigActionUpdate})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Snapshot.ConfigVersion != 2 || updated.Snapshot.MaxTimeoutMs != 120_000 {
		t.Fatalf("updated = %+v", updated)
	}
	_, err = admin.Update(current.Revision, next, "other", ConfigAction{Kind: ConfigActionUpdate})
	if !errors.Is(err, ErrConfigConflict) {
		t.Fatalf("stale update error = %v", err)
	}
	history, _ := fixture.store.History()
	if len(history) != 2 || history[0].Actor != "operator@example" {
		t.Fatalf("history = %+v", history)
	}
}

func TestSetWorkerDoesNotMutateStoreSliceWhenUpdateConflicts(t *testing.T) {
	t.Parallel()
	snapshot := adminTestSnapshot()
	snapshot.WorkerSettings = []config.WorkerSetting{{WorkerID: "worker-1", Enabled: true}}
	store := &sharedSliceConfigStore{record: ConfigRecord{Snapshot: snapshot, Revision: 1}}
	workers := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	service, err := NewAdminService(store, NewConfigCache(snapshot), workers, NewInFlightRegistry(), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.SetWorker(2, "worker-1", "drain", "admin")
	if !errors.Is(err, ErrConfigConflict) {
		t.Fatalf("SetWorker() error = %v, want revision conflict", err)
	}
	if store.record.Snapshot.WorkerSettings[0].Draining {
		t.Fatal("failed worker update mutated the store-owned settings slice")
	}
}

func TestAdminRollbackCreatesNewVersion(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	admin := fixture.admin
	current, _ := fixture.store.Current()
	next := current.Snapshot.Clone()
	next.MaxTimeoutMs = 10_000
	next.DefaultTimeoutMs = 5_000
	updated, err := admin.Update(current.Revision, next, "one", ConfigAction{Kind: ConfigActionUpdate})
	if err != nil {
		t.Fatal(err)
	}
	rolled, err := admin.Rollback(updated.Revision, 1, "two")
	if err != nil {
		t.Fatal(err)
	}
	if rolled.Snapshot.ConfigVersion != 3 || rolled.Snapshot.MaxTimeoutMs != current.Snapshot.MaxTimeoutMs {
		t.Fatalf("rollback = %+v", rolled)
	}
	if rolled.Action != (ConfigAction{Kind: ConfigActionRollback, ConfigVersion: 1}) {
		t.Fatalf("rollback action = %+v", rolled.Action)
	}
}

func TestRolloutStatesKeepExistingJSONValues(t *testing.T) {
	t.Parallel()

	status := RolloutStatus{
		ConfigVersion: 2,
		Control:       RolloutApplied,
		Workers:       []WorkerRollout{{WorkerID: sharedTestWorkerID, Status: RolloutPending}},
	}
	raw, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"config_version":2,"control":"applied","workers":[{"worker_id":"` + sharedTestWorkerID + `","status":"pending"}]}`
	if string(raw) != want {
		t.Fatalf("rollout JSON = %s", raw)
	}

	state, err := parseRolloutState("applied")
	if err != nil || state != RolloutApplied {
		t.Fatalf("parse applied rollout = %q, %v", state, err)
	}
	_, err = parseRolloutState("unhealthy")
	if err == nil {
		t.Fatal("unknown rollout state accepted")
	}
}

func TestWorkerLifecycleStopsNewRoutingWithoutCancellingActiveRequests(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	admin, workers := fixture.admin, fixture.workers
	out, err := workers.Register(context.Background(), &strawpb.RegisterRequest{WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 2})
	if err != nil || !out.OK {
		t.Fatalf("register = %+v, %v", out, err)
	}
	_, _ = workers.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{WorkerId: sharedTestWorkerID, SessionId: out.SessionID, Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, AvailableCapacity: 1, ActiveRequests: 1})
	current, _ := fixture.store.Current()
	_, err = admin.SetWorker(current.Revision, sharedTestWorkerID, WorkerActionDrain, "operator")
	if err != nil {
		t.Fatal(err)
	}
	actionRecord, _ := fixture.store.Current()
	wantAction := ConfigAction{Kind: ConfigActionWorker, WorkerAction: WorkerActionDrain, WorkerID: sharedTestWorkerID}
	if actionRecord.Action != wantAction {
		t.Fatalf("worker action = %+v, want %+v", actionRecord.Action, wantAction)
	}
	if got := workers.CandidatesForPool(config.DefaultPoolID); len(got) != 0 {
		t.Fatalf("draining candidates = %+v", got)
	}
	info := workers.Workers()
	if len(info) != 1 || info[0].State != RuntimeDraining || info[0].ActiveRequests != 1 {
		t.Fatalf("worker info = %+v", info)
	}
}

func TestSetupRolloutAcksReadsGeneratedRuntimeConfigAck(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	registered, err := fixture.workers.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 1,
	})
	if err != nil || !registered.OK {
		t.Fatalf("register = %+v, %v", registered, err)
	}

	subscriber := &testRolloutSubscriber{}
	err = fixture.admin.SetupRolloutAcks(subscriber)
	if err != nil {
		t.Fatalf("SetupRolloutAcks() error = %v", err)
	}
	data, err := (protojson.MarshalOptions{UseProtoNames: true}).Marshal(&strawpb.RuntimeConfigAck{
		WorkerId: sharedTestWorkerID, ConfigVersion: 1, Status: string(RolloutApplied),
	})
	if err != nil {
		t.Fatalf("marshal RuntimeConfigAck: %v", err)
	}
	subscriber.handler(&nats.Msg{Data: data})

	rollout := fixture.admin.Rollout()
	if rollout.ConfigVersion != 1 || len(rollout.Workers) != 1 || rollout.Workers[0].Status != RolloutApplied {
		t.Fatalf("rollout after generated ack = %+v", rollout)
	}
}

func TestPublishCurrentSeparatesWorkerSnapshotFromControlInvalidation(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	messages := capturedRuntimeMessages{}
	fixture.admin.publisher = messages
	current, err := fixture.store.Current()
	if err != nil {
		t.Fatalf("Current() error = %v", err)
	}
	next := current.Snapshot.Clone()
	next.WorkerSettings = []config.WorkerSetting{{WorkerID: adminRuntimeTestWorkerID, Enabled: false, Draining: true}}
	_, err = fixture.admin.Update(current.Revision, next, "operator", ConfigAction{Kind: ConfigActionUpdate})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	var workerSnapshot strawpb.RuntimeConfigSnapshot
	err = protojson.Unmarshal(messages[RuntimeSnapshotSubject], &workerSnapshot)
	if err != nil {
		t.Fatalf("unmarshal worker snapshot: %v", err)
	}
	if workerSnapshot.GetConfigVersion() != 2 || len(workerSnapshot.GetWorkerSettings()) != 1 {
		t.Fatalf("worker snapshot = %+v", &workerSnapshot)
	}
	setting := workerSnapshot.GetWorkerSettings()[0]
	if setting.GetWorkerId() != adminRuntimeTestWorkerID || setting.GetEnabled() || !setting.GetDraining() {
		t.Fatalf("worker setting = %+v", setting)
	}

	var controlSnapshot config.Snapshot
	err = json.Unmarshal(messages[runtimeConfigInvalidationSubject], &controlSnapshot)
	if err != nil {
		t.Fatalf("unmarshal Control snapshot: %v", err)
	}
	if controlSnapshot.ConfigVersion != 2 || len(controlSnapshot.ExecutorPools) == 0 {
		t.Fatalf("Control snapshot = %+v", controlSnapshot)
	}
}

func TestAdminCancellationInvokesRegisteredCancel(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	inflight := fixture.inflight
	cancelled := false
	inflight.Register(context.Background(), "req-1", func() { cancelled = true })
	if !inflight.Cancel(context.Background(), "req-1") || !cancelled {
		t.Fatal("CancelRequest did not invoke request cancellation")
	}
}

func TestAdminUpdateRejectsInvalidSnapshotWithoutPersistenceOrActivation(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	current, _ := fixture.store.Current()
	invalid := current.Snapshot.Clone()
	invalid.InjectionPolicies = []config.InjectionPolicy{{ID: "bad", Enabled: true, Operations: []config.InjectionOperation{{Op: "replace", HeaderName: "X-Test"}}}}

	_, err := fixture.admin.Update(current.Revision, invalid, "operator", ConfigAction{Kind: ConfigActionUpdate})
	if !errors.Is(err, config.ErrInvalidSnapshot) {
		t.Fatalf("Update() error = %v, want invalid snapshot", err)
	}
	got, _ := fixture.store.Current()
	if got.Revision != current.Revision || got.Snapshot.ConfigVersion != current.Snapshot.ConfigVersion {
		t.Fatalf("invalid update changed current record: before=%+v after=%+v", current, got)
	}
	history, _ := fixture.store.History()
	if len(history) != 1 {
		t.Fatalf("invalid update changed history: %+v", history)
	}
	if fixture.admin.cache.Snapshot().ConfigVersion != current.Snapshot.ConfigVersion {
		t.Fatal("invalid update changed active cache")
	}
}

func TestNewAdminServiceRejectsInvalidStoredSnapshot(t *testing.T) {
	t.Parallel()
	invalid := adminTestSnapshot()
	invalid.ExecutorPools[0].ExecutorType = "unsupported"
	cache := NewConfigCache(adminTestSnapshot())

	_, err := NewAdminService(NewMemoryConfigStore(invalid), cache, NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil), NewInFlightRegistry(), nil)
	if !errors.Is(err, config.ErrInvalidSnapshot) {
		t.Fatalf("NewAdminService() error = %v, want invalid stored snapshot", err)
	}
	if got := cache.Snapshot().ExecutorPools[0].ExecutorType; got != errorCategoryEgress {
		t.Fatalf("active cache executor type = %q, want %q", got, errorCategoryEgress)
	}
}

func TestConfigInvalidationAppliesDecodedSnapshotsAndIgnoresStaleVersions(t *testing.T) {
	fixture := newTestAdmin(t)
	registered, err := fixture.workers.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 1,
	})
	if err != nil || !registered.OK {
		t.Fatalf("register = %+v, %v", registered, err)
	}
	subscriber := &testConfigInvalidationSubscriber{}
	err = fixture.admin.SetupConfigInvalidation(subscriber)
	if err != nil {
		t.Fatalf("SetupConfigInvalidation() error = %v", err)
	}

	peerSnapshot := adminTestSnapshot()
	peerSnapshot.ConfigVersion = 2
	peerSnapshot.DefaultTimeoutMs = 0
	peerSnapshot.DestinationRules = []config.DestinationRule{{
		ID: "blocked", RuleType: "host", Action: "deny", Enabled: true,
		RawPattern: "Blocked.Example.", Normalized: testCNAMESuffix,
	}}
	peerSnapshot.WorkerSettings = []config.WorkerSetting{{WorkerID: sharedTestWorkerID, Enabled: false, Draining: true}}
	peerSnapshot.InjectionPolicies = []config.InjectionPolicy{{ID: "headers", Enabled: true, Operations: []config.InjectionOperation{{
		Op: testInjectionOpSet, HeaderName: testTraceHeaderName, ValueBase64: b64("peer-value"),
	}}}}
	raw, err := json.Marshal(peerSnapshot)
	if err != nil {
		t.Fatalf("marshal peer snapshot: %v", err)
	}
	subscriber.handler(&nats.Msg{Data: raw})

	active := fixture.admin.cache.Snapshot()
	if active.ConfigVersion != 2 || active.DefaultTimeoutMs != 0 || active.DestinationRules[0].Normalized != testCNAMESuffix {
		t.Fatalf("active peer snapshot = %+v", active)
	}
	if got := string(fixture.admin.cache.load().injectionOperations[0].Value); got != "peer-value" {
		t.Fatalf("cached peer injection value = %q, want %q", got, "peer-value")
	}
	workers := fixture.admin.workers.Workers()
	if len(workers) != 1 || workers[0].Enabled || !workers[0].Draining {
		t.Fatalf("worker view after peer invalidation = %+v", workers)
	}

	stale := adminTestSnapshot()
	stale.ConfigVersion = 1
	staleRaw, err := json.Marshal(stale)
	if err != nil {
		t.Fatalf("marshal stale snapshot: %v", err)
	}
	subscriber.handler(&nats.Msg{Data: staleRaw})
	if got := fixture.admin.cache.Snapshot().ConfigVersion; got != 2 {
		t.Fatalf("active version after stale invalidation = %d, want 2", got)
	}

	subscriber.handler(&nats.Msg{Data: []byte(`{"config_version":"invalid"}`)})
	if got := fixture.admin.cache.Snapshot().ConfigVersion; got != 2 {
		t.Fatalf("active version after malformed invalidation = %d, want 2", got)
	}
}

func TestRunRepublisherDoesNotReloadOrRevalidateSnapshot(t *testing.T) {
	store := &countingRuntimeConfigStore{RuntimeConfigStore: NewMemoryConfigStore(adminTestSnapshot())}
	service, err := NewAdminService(store, NewConfigCache(adminTestSnapshot()), NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil), NewInFlightRegistry(), nil)
	if err != nil {
		t.Fatal(err)
	}
	publisher := &periodicSnapshotPublisher{published: make(chan string, 2)}
	service.publisher = publisher
	go service.RunRepublisher(t.Context())

	wantSubjects := []string{runtimeConfigInvalidationSubject, RuntimeSnapshotSubject}
	for _, want := range wantSubjects {
		select {
		case subject := <-publisher.published:
			if subject != want {
				t.Fatalf("periodic publish subject = %q, want %q", subject, want)
			}
		case <-time.After(republishInterval + time.Second):
			t.Fatal("republisher did not publish the active snapshot")
		}
	}

	if got := store.currentCalls.Load(); got != 1 {
		t.Fatalf("durable configuration reads = %d, want only the initial load", got)
	}
}

func TestAdminUpdatePersistsNormalizedRulesAndRollbackRemainsValid(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	current, _ := fixture.store.Current()
	next := current.Snapshot.Clone()
	next.DestinationRules = []config.DestinationRule{{ID: "blocked", RuleType: "host", Action: "deny", Enabled: true, RawPattern: "Blocked.Example.", Normalized: "stale.example"}}
	next.InjectionPolicies = []config.InjectionPolicy{{ID: "headers", Enabled: true, Operations: []config.InjectionOperation{{Op: "set", HeaderName: testTraceHeaderName, ValueBase64: base64.StdEncoding.EncodeToString([]byte("one"))}}}}

	updated, err := fixture.admin.Update(current.Revision, next, "operator", ConfigAction{Kind: ConfigActionUpdate})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got := updated.Snapshot.DestinationRules[0].Normalized; got != "blocked.example" {
		t.Fatalf("persisted normalized destination = %q", got)
	}
	rolled, err := fixture.admin.Rollback(updated.Revision, current.Snapshot.ConfigVersion, "operator")
	if err != nil {
		t.Fatalf("Rollback() error = %v", err)
	}
	if rolled.Snapshot.ConfigVersion != updated.Snapshot.ConfigVersion+1 || len(rolled.Snapshot.DestinationRules) != 0 {
		t.Fatalf("rollback = %+v, want valid prior snapshot as a new version", rolled)
	}
	_, err = config.PrepareSnapshot(rolled.Snapshot)
	if err != nil {
		t.Fatalf("rolled snapshot is not valid: %v", err)
	}
}

func TestAdminAcceptsExecutableSnapshot(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	current, _ := fixture.store.Current()
	next := current.Snapshot.Clone()
	next.FingerprintProfiles = []config.FingerprintProfile{{
		Name: fingerprintProfileChrome120, ScopeType: "global", SupportedByWorker: true, Enabled: true,
		ExecutorType: "egress", ProfileRef: fingerprintProfileChrome120, ContractRevision: "tls-client-v1.15.1-http1-http2",
	}}

	_, err := fixture.admin.Update(current.Revision, next, "operator", ConfigAction{Kind: ConfigActionUpdate})
	if err != nil {
		t.Fatalf("Update() rejected executable snapshot: %v", err)
	}
}
