package testutil

import (
	"sync"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
)

const embeddedNATSReadyTimeout = 5 * time.Second

type FakeNATSServer struct {
	server *natsserver.Server
	once   sync.Once
}

func NewFakeNATSServer(t testing.TB, maxPayload int32) *FakeNATSServer {
	t.Helper()

	srv, err := natsserver.NewServer(&natsserver.Options{
		Host:       "127.0.0.1",
		Port:       -1,
		MaxPayload: maxPayload,
		NoLog:      true,
		NoSigs:     true,
	})
	if err != nil {
		t.Fatalf("create embedded NATS server: %v", err)
	}

	srv.Start()

	if !srv.ReadyForConnections(embeddedNATSReadyTimeout) {
		srv.Shutdown()
		srv.WaitForShutdown()
		t.Fatal("embedded NATS server did not become ready")
	}

	fake := &FakeNATSServer{server: srv}
	t.Cleanup(fake.Close)

	return fake
}

func (s *FakeNATSServer) URL() string {
	return s.server.ClientURL()
}

func (s *FakeNATSServer) Close() {
	s.once.Do(func() {
		s.server.Shutdown()
		s.server.WaitForShutdown()
	})
}
