package control

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestJetStreamRuntimeState(t *testing.T) {
	url := os.Getenv("STRAW_TEST_NATS_URL")
	if url == "" {
		t.Skip("set STRAW_TEST_NATS_URL to run the JetStream integration test")
	}

	conn, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	js, err := jetstream.New(conn)
	if err != nil {
		t.Fatal(err)
	}
	bucket := fmt.Sprintf("STRAW_TEST_STATE_%d", time.Now().UnixNano())
	state, err := NewJetStreamRuntimeState(ctx, conn, bucket, "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = js.DeleteKeyValue(context.Background(), bucket) })

	const workerID = "worker-a"
	worker := workerSession{SessionID: "integration-session", RegisteredAt: time.Now()}
	const workerTTL = 2 * time.Second
	err = state.putWorker(ctx, workerID, worker, workerTTL)
	if err != nil {
		t.Fatal(err)
	}
	got, exists, err := state.worker(ctx, workerID)
	if err != nil || !exists || got.SessionID != worker.SessionID {
		t.Fatalf("worker read = %+v, %v, %v", got, exists, err)
	}
	time.Sleep(1200 * time.Millisecond)
	worker.HasHeartbeat = true
	worker.LastHeartbeat = time.Now()
	updated, updateErr := state.heartbeatWorker(ctx, workerID, worker.SessionID, worker, workerTTL)
	if updateErr != nil || !updated {
		t.Fatalf("heartbeat update = %v, %v", updated, updateErr)
	}
	time.Sleep(1200 * time.Millisecond)
	got, exists, err = state.worker(ctx, workerID)
	if err != nil || !exists || !got.HasHeartbeat {
		t.Fatalf("worker did not survive renewed heartbeat TTL = %+v, %v, %v", got, exists, err)
	}
	updated, updateErr = state.heartbeatWorker(ctx, workerID, "old-session", worker, workerTTL)
	if updateErr != nil || updated {
		t.Fatalf("stale heartbeat update = %v, %v", updated, updateErr)
	}

	const concurrentHeartbeats = 12
	type heartbeatResult struct {
		updated bool
		err     error
	}
	results := make(chan heartbeatResult, concurrentHeartbeats)
	start := make(chan struct{})
	for range concurrentHeartbeats {
		go func() {
			<-start
			ok, err := state.heartbeatWorker(ctx, workerID, worker.SessionID, worker, workerTTL)
			results <- heartbeatResult{updated: ok, err: err}
		}()
	}
	close(start)
	updates := 0
	for range concurrentHeartbeats {
		result := <-results
		if result.err != nil {
			t.Fatalf("concurrent heartbeat: %v", result.err)
		}
		if result.updated {
			updates++
		}
	}
	if updates == 0 {
		t.Fatal("concurrent heartbeats did not update the worker")
	}
	got, exists, err = state.worker(ctx, workerID)
	if err != nil || !exists || got.SessionID != worker.SessionID {
		t.Fatalf("worker after concurrent heartbeats = %+v, %v, %v", got, exists, err)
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

	registry := NewSharedWorkerRegistry(ctx, DefaultWorkerTimings(), nil, state, workerTTL)
	registered, registerErr := registry.Register(ctx, &strawpb.RegisterRequest{
		WorkerId: "registry-worker", ExecutorType: errorCategoryEgress, ProtocolMajor: ProtocolMajor, MaxConcurrency: 4,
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
	if candidates := registry.CandidatesForPool("default", "default"); len(candidates) != 1 || candidates[0].AvailableCap != 3 {
		t.Fatalf("shared registry candidates = %+v", candidates)
	}
	if stats := registry.Stats(); stats.Sessions < 1 || stats.Available < 1 || stats.AvailableCapacity < 3 {
		t.Fatalf("shared registry stats = %+v", stats)
	}
	registry.RecordFailure("registry-worker")
	registry.RecordFailure("registry-worker")
	registry.RecordFailure("registry-worker")
	if candidates := registry.CandidatesForPool("default", "default"); len(candidates) != 0 {
		t.Fatalf("shared registry cooldown candidates = %+v", candidates)
	}

	const expiringWorkerID = "worker-expiring"
	err = state.putWorker(ctx, expiringWorkerID, workerSession{SessionID: "expiring"}, time.Second)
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

	err = state.setSticky(ctx, "deploy/a", "session a", workerID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	value, found, getErr := state.getSticky(ctx, "deploy/a", "session a")
	if getErr != nil || !found || value != workerID {
		t.Fatalf("sticky read = %q, %v, %v", value, found, getErr)
	}
	expiresBy := time.Now().Add(3 * time.Second)
	for {
		_, found, getErr := state.getSticky(ctx, "deploy/a", "session a")
		if getErr != nil {
			t.Fatal(getErr)
		}
		if !found {
			break
		}
		if time.Now().After(expiresBy) {
			t.Fatal("JetStream KV key did not expire")
		}
		time.Sleep(50 * time.Millisecond)
	}

	const requestID = "request-a"
	claimed, claimErr := state.claimRequest(ctx, requestID, "deploy/a", "control-a", workerTTL)
	if claimErr != nil || !claimed {
		t.Fatalf("claim request = %v, %v", claimed, claimErr)
	}
	time.Sleep(1200 * time.Millisecond)
	renewed, renewErr := state.renewRequest(ctx, requestID, "control-a", workerTTL)
	if renewErr != nil || !renewed {
		t.Fatalf("renew request = %v, %v", renewed, renewErr)
	}
	time.Sleep(1200 * time.Millisecond)
	owner, found, ownerErr := state.requestOwner(ctx, requestID)
	if ownerErr != nil || !found || owner != "control-a" {
		t.Fatalf("request owner after renewal = %q, %v, %v", owner, found, ownerErr)
	}
	expiresBy = time.Now().Add(3 * time.Second)
	for {
		_, found, ownerErr = state.requestOwner(ctx, requestID)
		if ownerErr != nil {
			t.Fatal(ownerErr)
		}
		if !found {
			break
		}
		if time.Now().After(expiresBy) {
			t.Fatal("JetStream KV request key did not expire")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
