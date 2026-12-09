package control

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func newIntegrationRuntimeState(t *testing.T) (context.Context, *JetStreamRuntimeState) {
	t.Helper()
	url := os.Getenv("STRAW_TEST_NATS_URL")
	if url == "" {
		t.Skip("set STRAW_TEST_NATS_URL to run the JetStream integration test")
	}

	conn, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)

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
	return ctx, state
}

func TestJetStreamRuntimeState(t *testing.T) {
	ctx, state := newIntegrationRuntimeState(t)

	const workerID = "worker-a"
	worker := workerSession{SessionID: "integration-session", RegisteredAt: time.Now()}
	const workerTTL = 2 * time.Second
	err := state.putWorker(ctx, workerID, worker, workerTTL)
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
}
