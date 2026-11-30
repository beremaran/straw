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

var stickyHACounter atomic.Int64

// startStickyHAState opens an embedded JetStream-backed RuntimeState for sticky contract tests.
func startStickyHAState(t *testing.T) *JetStreamRuntimeState {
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

	bucket := fmt.Sprintf("STRAW_CONTRACT_STICKY_%d_%d", time.Now().UnixNano(), stickyHACounter.Add(1))
	state, err := NewJetStreamRuntimeState(context.Background(), conn, bucket, "contract")
	if err != nil {
		t.Fatalf("create JetStream runtime state: %v", err)
	}

	return state
}

// runStickyBackendContract verifies the StickyBackend contract on any implementation.
func runStickyBackendContract(t *testing.T, name string, newBackend func(t *testing.T) StickyBackend) {
	t.Run(name, func(t *testing.T) {
		ctx := context.Background()
		backend := newBackend(t)
		const ttl = time.Hour

		// Unpinned sessions stay unpinned.
		got, found, err := backend.Get(ctx, "session-a")
		if err != nil || found || got != "" {
			t.Fatalf("Get() = %q, %v, %v", got, found, err)
		}

		// Set pins the session, and Get returns that pin.
		if err := backend.Set(ctx, "session-a", "worker-a", ttl); err != nil {
			t.Fatalf("Set() = %v", err)
		}
		got, found, err = backend.Get(ctx, "session-a")
		if err != nil || !found || got != "worker-a" {
			t.Fatalf("Get() = %q, %v, %v", got, found, err)
		}

		// Re-Set overwrites the previous pin.
		if err := backend.Set(ctx, "session-a", "worker-b", ttl); err != nil {
			t.Fatalf("Set() = %v", err)
		}
		got, found, err = backend.Get(ctx, "session-a")
		if err != nil || !found || got != "worker-b" {
			t.Fatalf("Get() = %q, %v, %v", got, found, err)
		}

		// Sessions are independent: a new session stays unpinned.
		got, found, err = backend.Get(ctx, "session-b")
		if err != nil || found || got != "" {
			t.Fatalf("Get() = %q, %v, %v", got, found, err)
		}

		if err := backend.Set(ctx, "session-b", "worker-b", ttl); err != nil {
			t.Fatalf("Set() = %v", err)
		}
		got, found, err = backend.Get(ctx, "session-b")
		if err != nil || !found || got != "worker-b" {
			t.Fatalf("Get() = %q, %v, %v", got, found, err)
		}
	})
}

func TestStickyBackendContractMemoryAndJetStream(t *testing.T) {
	runStickyBackendContract(t, "memory", func(_ *testing.T) StickyBackend {
		return NewStickyStore(time.Now)
	})
	runStickyBackendContract(t, "jetstream", func(_ *testing.T) StickyBackend {
		return NewSharedStickyBackend(startStickyHAState(t))
	})
}
