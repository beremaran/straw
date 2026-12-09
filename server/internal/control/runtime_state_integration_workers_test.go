package control

import (
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestJetStreamRuntimeStateFailureCooldown(t *testing.T) {
	ctx, state := newIntegrationRuntimeState(t)

	const workerID = "worker-a"
	worker := workerSession{SessionID: "integration-session", RegisteredAt: time.Now()}
	const workerTTL = 2 * time.Second
	err := state.putWorker(ctx, workerID, worker, workerTTL)
	if err != nil {
		t.Fatal(err)
	}

	timings := WorkerTimings{CooldownFailureCount: 2, CooldownWindow: 5 * time.Second, CooldownDuration: time.Second}
	err = state.recordWorkerFailure(ctx, workerID, timings)
	if err != nil {
		t.Fatal(err)
	}
	cooling, checkErr := state.workerCoolingDown(ctx, workerID, worker.SessionID)
	if checkErr != nil || cooling {
		t.Fatalf("cooldown after first failure = %v, %v", cooling, checkErr)
	}
	err = state.recordWorkerFailure(ctx, workerID, timings)
	if err != nil {
		t.Fatal(err)
	}
	cooling, checkErr = state.workerCoolingDown(ctx, workerID, worker.SessionID)
	if checkErr != nil || !cooling {
		t.Fatalf("cooldown after second failure = %v, %v", cooling, checkErr)
	}
}

func TestJetStreamRuntimeStateSharedRegistry(t *testing.T) {
	ctx, state := newIntegrationRuntimeState(t)
	const workerTTL = 2 * time.Second

	registry := NewSharedWorkerRegistry(ctx, DefaultWorkerTimings(), nil, state, workerTTL)
	registered, registerErr := registry.Register(ctx, &strawpb.RegisterRequest{
		WorkerId: "registry-worker", ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 4,
	})
	if registerErr != nil || !registered.OK {
		t.Fatalf("shared registry Register() = %+v, %v", registered, registerErr)
	}
	registryOK, registerErr := registry.Heartbeat(ctx, &strawpb.HeartbeatRequest{
		WorkerId: "registry-worker", SessionId: registered.SessionID, Health: strawpb.WorkerHealth_WORKER_HEALTH_READY,
		MaxConcurrency: 4, AvailableCapacity: 3,
	})
	if registerErr != nil || !registryOK {
		t.Fatalf("shared registry Heartbeat() = %v, %v", registryOK, registerErr)
	}
	if candidates := registry.CandidatesForPool("default"); len(candidates) != 1 || candidates[0].AvailableCap != 3 {
		t.Fatalf("shared registry candidates = %+v", candidates)
	}
	if stats := registry.Stats(); stats.Sessions < 1 || stats.Available < 1 || stats.AvailableCapacity < 3 {
		t.Fatalf("shared registry stats = %+v", stats)
	}
	registry.RecordFailure("registry-worker")
	registry.RecordFailure("registry-worker")
	registry.RecordFailure("registry-worker")
	if candidates := registry.CandidatesForPool("default"); len(candidates) != 0 {
		t.Fatalf("shared registry cooldown candidates = %+v", candidates)
	}
}

func TestJetStreamRuntimeStateWorkerExpiry(t *testing.T) {
	ctx, state := newIntegrationRuntimeState(t)

	const expiringWorkerID = "worker-expiring"
	err := state.putWorker(ctx, expiringWorkerID, workerSession{SessionID: "expiring"}, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	workerExpiresBy := time.Now().Add(3 * time.Second)
	for {
		_, workerFound, err := state.worker(ctx, expiringWorkerID)
		if err != nil {
			t.Fatal(err)
		}
		if !workerFound {
			break
		}
		if time.Now().After(workerExpiresBy) {
			t.Fatal("JetStream worker key did not expire")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
