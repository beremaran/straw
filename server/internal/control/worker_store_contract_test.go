package control

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

var workerStoreHACounter atomic.Int64

// startWorkerStoreHAState opens an embedded JetStream-backed RuntimeState for contract tests.
func startWorkerStoreHAState(t *testing.T) *JetStreamRuntimeState {
	t.Helper()

	srv, err := natsserver.NewServer(&natsserver.Options{
		Host:       "127.0.0.1",
		Port:       -1,
		JetStream:  true,
		NoLog:      true,
		NoSigs:     true,
		MaxPayload: 1024 * 1024,
	})
	if err != nil {
		t.Fatalf("create embedded JetStream server: %v", err)
	}

	srv.Start()
	if !srv.ReadyForConnections(5 * time.Second) {
		t.Fatal("embedded JetStream server did not become ready")
	}

	t.Cleanup(func() {
		srv.Shutdown()
		srv.WaitForShutdown()
	})

	conn, err := nats.Connect(srv.ClientURL())
	if err != nil {
		t.Fatalf("connect embedded JetStream server: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	bucket := fmt.Sprintf("STRAW_CONTRACT_WORKER_%d_%d", time.Now().UnixNano(), workerStoreHACounter.Add(1))
	state, err := NewJetStreamRuntimeState(context.Background(), conn, bucket, "contract")
	if err != nil {
		t.Fatalf("create JetStream runtime state: %v", err)
	}

	return state
}

// runWorkerStoreContract verifies the shared workerStore contract on any implementation.
func runWorkerStoreContract(t *testing.T, name string, newStore func(t *testing.T) workerStore) {
	t.Run(name, func(t *testing.T) {
		ctx := context.Background()
		store := newStore(t)
		const workerTTL = time.Hour
		worker := workerSession{
			SessionID:      "session-contract",
			ExecutorType:   errorCategoryEgress,
			RegisteredAt:   time.Now(),
			MaxConcurrency: 4,
		}

		if err := store.putWorker(ctx, "worker-a", worker, workerTTL); err != nil {
			t.Fatalf("putWorker() = %v", err)
		}
		got, exists, err := store.worker(ctx, "worker-a")
		if err != nil || !exists || got.SessionID != worker.SessionID {
			t.Fatalf("worker() = %+v, %v, %v", got, exists, err)
		}

		ok, err := store.heartbeatWorker(ctx, "worker-a", "session-contract", workerSession{SessionID: "session-contract", ExecutorType: errorCategoryEgress, MaxConcurrency: 4, RegisteredAt: time.Now()}, workerTTL)
		if err != nil || !ok {
			t.Fatalf("heartbeatWorker() = %v, %v", ok, err)
		}

		stale, err := store.heartbeatWorker(ctx, "worker-a", "stale-session", worker, workerTTL)
		if err != nil || stale {
			t.Fatalf("stale heartbeatWorker() = %v, %v", stale, err)
		}

		_, exists, err = store.worker(ctx, "worker-b")
		if err != nil || exists {
			t.Fatalf("missing worker() exists = %v", exists)
		}

		workers, err := store.workers(ctx)
		if err != nil || len(workers) != 1 || workers["worker-a"].SessionID != "session-contract" {
			t.Fatalf("workers() = %+v, %v", workers, err)
		}

		timings := WorkerTimings{
			CooldownFailureCount: 2,
			CooldownWindow:       time.Hour,
			CooldownDuration:     workerTTL,
		}

		if err := store.recordWorkerFailure(ctx, "worker-a", timings); err != nil {
			t.Fatalf("recordWorkerFailure() = %v", err)
		}
		cooling, err := store.workerCoolingDown(ctx, "worker-a", "session-contract")
		if err != nil || cooling {
			t.Fatalf("cooling worker before threshold = %v, %v", cooling, err)
		}

		if err := store.recordWorkerFailure(ctx, "worker-a", timings); err != nil {
			t.Fatalf("recordWorkerFailure() = %v", err)
		}
		cooling, err = store.workerCoolingDown(ctx, "worker-a", "session-contract")
		if err != nil || !cooling {
			t.Fatalf("cooling worker at threshold = %v, %v", cooling, err)
		}

		cooling, err = store.workerCoolingDown(ctx, "worker-a", "wrong-session")
		if err != nil || cooling {
			t.Fatalf("mismatched session cooling = %v, %v", cooling, err)
		}
	})
}

func TestWorkerStoreContractMemoryAndJetStream(t *testing.T) {
	runWorkerStoreContract(t, "memory", func(_ *testing.T) workerStore {
		return newMemoryWorkerStore(time.Now)
	})
	runWorkerStoreContract(t, "jetstream", func(_ *testing.T) workerStore {
		return startWorkerStoreHAState(t)
	})
}
