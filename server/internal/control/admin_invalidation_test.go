package control

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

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
	if active.ConfigVersion != 2 || active.DefaultTimeoutMs == 0 || active.DestinationRules[0].Normalized != testCNAMESuffix {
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

	nonExecutable := adminTestSnapshot()
	nonExecutable.ConfigVersion = 3
	nonExecutable.ExecutorPools[0].ExecutorType = "http"
	raw, err = json.Marshal(nonExecutable)
	if err != nil {
		t.Fatalf("marshal non-executable snapshot: %v", err)
	}
	subscriber.handler(&nats.Msg{Data: raw})
	if got := fixture.admin.cache.Snapshot().ConfigVersion; got != 2 {
		t.Fatalf("active version after non-executable invalidation = %d, want 2", got)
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
