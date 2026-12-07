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

var inflightHACounter atomic.Int64

func startInFlightHAState(t *testing.T) *JetStreamRuntimeState {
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

	bucket := fmt.Sprintf("STRAW_CONTRACT_INFLIGHT_%d_%d", time.Now().UnixNano(), inflightHACounter.Add(1))
	state, err := NewJetStreamRuntimeState(context.Background(), conn, bucket, "contract")
	if err != nil {
		t.Fatalf("create JetStream runtime state: %v", err)
	}

	return state
}

func runInFlightContract(t *testing.T, name string, newRegistry func(t *testing.T) *InFlightRegistry) {
	t.Run(name, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)

		registry := newRegistry(t)

		registry.Register(ctx, "req-a", cancel)
		found := false
		for _, entry := range registry.Requests(ctx) {
			if entry.RequestID == "req-a" {
				found = true
			}
		}
		if !found {
			t.Fatalf("Requests() missing req-a after Register(): %+v", registry.Requests(ctx))
		}

		if !registry.Cancel(ctx, "req-a") {
			t.Fatal("Cancel() = false for registered request")
		}
		if registry.Cancel(ctx, "unknown-request") {
			t.Fatal("Cancel() = true for unknown request")
		}

		registry.Deregister(ctx, "req-a")
		for _, entry := range registry.Requests(ctx) {
			if entry.RequestID == "req-a" {
				t.Fatalf("Requests() still lists req-a after Deregister(): %+v", registry.Requests(ctx))
			}
		}
	})
}

func TestInFlightContractMemoryAndShared(t *testing.T) {
	runInFlightContract(t, "memory", func(_ *testing.T) *InFlightRegistry {
		return NewInFlightRegistry()
	})
	runInFlightContract(t, "shared", func(_ *testing.T) *InFlightRegistry {
		return NewSharedInFlightRegistry(startInFlightHAState(t), "control-test", time.Hour, nil)
	})
}
