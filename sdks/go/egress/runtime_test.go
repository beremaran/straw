package egress

import (
	"context"
	"errors"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func runtimeTestIdentity(t *testing.T, workerID string) Identity {
	t.Helper()

	return Identity{WorkerID: workerID, ExecutorType: ExecutorTypeREST[strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS]}
}

func TestRequestStopsWhenContextIsCancelledInFlight(t *testing.T) {
	t.Parallel()

	conn := &cancellationNATSConn{started: make(chan struct{}), release: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := request(ctx, conn, "subject", nil, time.Second)
		done <- err
	}()

	<-conn.started
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("request error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		close(conn.release)
		<-done
		t.Fatal("request did not stop after its context was cancelled")
	}
}

func TestRequestUsesTimeoutWhenContextHasNoDeadline(t *testing.T) {
	t.Parallel()

	conn := &cancellationNATSConn{started: make(chan struct{}), release: make(chan struct{})}
	_, err := request(context.Background(), conn, "subject", nil, 10*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("request error = %v, want context.DeadlineExceeded", err)
	}
}

func TestUnmarshalRuntimeConfigSnapshotReadsWorkerFields(t *testing.T) {
	t.Parallel()

	data := []byte(`{"configVersion":"7","workerSettings":[{"workerId":"worker-a","enabled":false,"draining":true}]}`)
	snapshot, err := unmarshalRuntimeConfigSnapshot(data)
	if err != nil {
		t.Fatalf("unmarshalRuntimeConfigSnapshot() error = %v", err)
	}
	if snapshot.GetConfigVersion() != 7 || len(snapshot.GetWorkerSettings()) != 1 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	setting := snapshot.GetWorkerSettings()[0]
	if setting.GetWorkerId() != "worker-a" || setting.GetEnabled() || !setting.GetDraining() {
		t.Fatalf("worker setting = %+v", setting)
	}
}
