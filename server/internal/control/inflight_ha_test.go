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

var inflightHAPairCounter atomic.Int64

func startInFlightHACluster(t *testing.T) (context.Context, *JetStreamRuntimeState, *JetStreamRuntimeState, *nats.Conn, *nats.Conn) {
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

	bucket := fmt.Sprintf("STRAW_HA_INFLIGHT_%d_%d", time.Now().UnixNano(), inflightHAPairCounter.Add(1))

	conns := make([]*nats.Conn, 2)
	states := make([]*JetStreamRuntimeState, 2)
	for i := range 2 {
		conn, connectErr := nats.Connect(srv.ClientURL())
		if connectErr != nil {
			t.Fatalf("connect embedded JetStream server: %v", connectErr)
		}
		t.Cleanup(conn.Close)

		state, stateErr := NewJetStreamRuntimeState(context.Background(), conn, bucket, "ha")
		if stateErr != nil {
			t.Fatalf("create JetStream runtime state: %v", stateErr)
		}
		conns[i] = conn
		states[i] = state
	}

	return context.Background(), states[0], states[1], conns[0], conns[1]
}

func waitForCondition(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before deadline")
}

func requestsContain(ctx context.Context, registry *InFlightRegistry, requestID string) bool {
	for _, entry := range registry.Requests(ctx) {
		if entry.RequestID == requestID {
			return true
		}
	}
	return false
}

func TestInFlightSharedAcrossTwoControls(t *testing.T) {
	ctx, stateA, stateB, connA, connB := startInFlightHACluster(t)

	registryA := NewSharedInFlightRegistry(stateA, "control-a", 6*time.Second, connA)
	registryB := NewSharedInFlightRegistry(stateB, "control-b", 6*time.Second, connB)

	if err := registryA.SetupRemoteCancellation(connA); err != nil {
		t.Fatal(err)
	}
	if err := registryB.SetupRemoteCancellation(connB); err != nil {
		t.Fatal(err)
	}

	var cancelledA atomic.Bool
	var cancelledB atomic.Bool

	registryA.Register(ctx, "req-ha", func() { cancelledA.Store(true) })
	if !requestsContain(ctx, registryB, "req-ha") {
		t.Fatal("second control does not see request registered by first control")
	}

	registryB.Register(ctx, "req-ha", func() { cancelledB.Store(true) })
	if !cancelledB.Load() {
		t.Fatal("second control did not reject duplicate claim for req-ha")
	}
	if cancelledA.Load() {
		t.Fatal("first control was cancelled by duplicate claim from second control")
	}

	if !registryB.Cancel(ctx, "req-ha") {
		t.Fatal("Cancel from second control = false for request owned by first control")
	}
	waitForCondition(t, 5*time.Second, cancelledA.Load)

	registryA.Deregister(ctx, "req-ha")
	if requestsContain(ctx, registryB, "req-ha") {
		t.Fatal("second control still lists req-ha after first control deregistered it")
	}

	var cancelledC atomic.Bool
	registryB.Register(ctx, "req-ha", func() { cancelledC.Store(true) })
	if cancelledC.Load() {
		t.Fatal("second control could not claim req-ha after first control released it")
	}
	if !requestsContain(ctx, registryA, "req-ha") {
		t.Fatal("first control does not see request registered by second control")
	}
}
