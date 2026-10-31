package control

import (
	"context"
	"sync"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestWorkerRegistryStoreBehavior(t *testing.T) {
	for _, test := range []struct {
		name string
		new  func(WorkerTimings) *WorkerRegistry
	}{
		{name: "memory", new: func(timings WorkerTimings) *WorkerRegistry { return NewDeploymentWorkerRegistry(timings, nil) }},
		{name: "runtime state", new: func(timings WorkerTimings) *WorkerRegistry {
			return NewSharedWorkerRegistry(context.Background(), timings, nil, newFakeRuntimeState(), time.Minute)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			timings := DefaultWorkerTimings()
			timings.CooldownFailureCount = 2
			timings.CooldownWindow = time.Second
			timings.CooldownDuration = 30 * time.Millisecond
			registry := test.new(timings)
			request := &strawpb.RegisterRequest{WorkerId: "store-worker", ExecutorType: errorCategoryEgress, ProtocolMajor: ProtocolMajor, MaxConcurrency: 8}
			registered, err := registry.Register(context.Background(), request)
			if err != nil || !registered.OK {
				t.Fatalf("Register() = %+v, %v", registered, err)
			}
			ok, err := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
				WorkerId: request.WorkerId, SessionId: registered.SessionID,
				Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, MaxConcurrency: 8, AvailableCapacity: 5,
			})
			if err != nil || !ok {
				t.Fatalf("Heartbeat() = %v, %v", ok, err)
			}
			if got := registry.CandidatesForPool("default", "default"); len(got) != 1 || got[0].AvailableCap != 5 {
				t.Fatalf("CandidatesForPool() = %+v", got)
			}
			stats := registry.Stats()
			if stats.Sessions != 1 || stats.Available != 1 || stats.MaxConcurrency != 8 || stats.AvailableCapacity != 5 {
				t.Fatalf("Stats() = %+v", stats)
			}
			infos := registry.Workers()
			if len(infos) != 1 || infos[0].SessionID != registered.SessionID || infos[0].AvailableCapacity != 5 {
				t.Fatalf("Workers() = %+v", infos)
			}

			registry.RecordFailure(request.WorkerId)
			registry.RecordFailure(request.WorkerId)
			if got := registry.CandidatesForPool("default", "default"); len(got) != 0 {
				t.Fatalf("cooling worker candidates = %+v", got)
			}
			if stats := registry.Stats(); stats.Available != 0 {
				t.Fatalf("cooling worker stats = %+v", stats)
			}
			if infos := registry.Workers(); len(infos) != 1 || infos[0].State != RuntimeCooldown {
				t.Fatalf("cooling worker info = %+v", infos)
			}
			time.Sleep(timings.CooldownDuration + 10*time.Millisecond)
			if got := registry.CandidatesForPool("default", "default"); len(got) != 1 {
				t.Fatalf("candidates after cooldown = %+v", got)
			}

			replacement, err := registry.Register(context.Background(), request)
			if err != nil || !replacement.OK || replacement.SessionID == registered.SessionID {
				t.Fatalf("replacement Register() = %+v, %v", replacement, err)
			}
			ok, err = registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{WorkerId: request.WorkerId, SessionId: registered.SessionID})
			if err != nil || ok {
				t.Fatalf("stale Heartbeat() = %v, %v", ok, err)
			}
		})
	}
}

func TestMemoryWorkerStoreConcurrentHeartbeats(t *testing.T) {
	store := newMemoryWorkerStore(time.Now)
	worker := workerSession{SessionID: "memory-session", RegisteredAt: time.Now()}
	err := store.putWorker(context.Background(), "worker-a", worker, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	const count = 32
	var wg sync.WaitGroup
	for range count {
		wg.Go(func() {
			updated, err := store.heartbeatWorker(context.Background(), "worker-a", worker.SessionID, worker, time.Minute)
			if err != nil || !updated {
				t.Errorf("concurrent heartbeat = %v, %v", updated, err)
			}
		})
	}
	wg.Wait()
	_, found, err := store.worker(context.Background(), "worker-a")
	if err != nil || !found {
		t.Fatalf("worker after concurrent heartbeats found=%v err=%v", found, err)
	}
}

func TestMemoryHeartbeatPreservesConcurrentFailureState(t *testing.T) {
	store := newMemoryWorkerStore(time.Now)
	worker := workerSession{SessionID: "failure-session", RegisteredAt: time.Now()}
	err := store.putWorker(context.Background(), "worker-a", worker, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	timings := WorkerTimings{CooldownFailureCount: 3, CooldownWindow: time.Minute, CooldownDuration: time.Minute}
	err = store.recordWorkerFailure(context.Background(), "worker-a", timings)
	if err != nil {
		t.Fatal(err)
	}
	err = store.recordWorkerFailure(context.Background(), "worker-a", timings)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := store.heartbeatWorker(context.Background(), "worker-a", worker.SessionID, worker, time.Minute)
	if err != nil || !updated {
		t.Fatalf("heartbeat after failures = %v, %v", updated, err)
	}
	err = store.recordWorkerFailure(context.Background(), "worker-a", timings)
	if err != nil {
		t.Fatal(err)
	}
	coolingDown, err := store.workerCoolingDown(context.Background(), "worker-a", worker.SessionID)
	if err != nil || !coolingDown {
		t.Fatalf("cooldown after heartbeat = %v, %v", coolingDown, err)
	}
}

func TestMemoryWorkerStoreExpiresWorkerAndFencesHeartbeat(t *testing.T) {
	now := time.Now()
	store := newMemoryWorkerStore(func() time.Time { return now })
	worker := workerSession{SessionID: "memory-session", RegisteredAt: now}
	err := store.putWorker(context.Background(), "worker-a", worker, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := store.heartbeatWorker(context.Background(), "worker-a", "old-session", worker, time.Second)
	if err != nil || ok {
		t.Fatalf("stale heartbeat = %v, %v", ok, err)
	}
	now = now.Add(time.Second)
	var found bool
	_, found, err = store.worker(context.Background(), "worker-a")
	if err != nil || found {
		t.Fatalf("expired worker lookup found=%v err=%v", found, err)
	}
	ok, err = store.heartbeatWorker(context.Background(), "worker-a", worker.SessionID, worker, time.Second)
	if err != nil || ok {
		t.Fatalf("heartbeat after expiry = %v, %v", ok, err)
	}
}
