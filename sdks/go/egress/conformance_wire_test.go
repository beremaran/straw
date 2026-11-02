package egress

import (
	"sync"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
)

const conformanceNATSReadyTimeout = 5 * time.Second

type conformanceWireServer struct {
	server *natsserver.Server
	once   sync.Once
}

func newConformanceWireServer(t testing.TB, maxPayload int32) *conformanceWireServer {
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
	if !srv.ReadyForConnections(conformanceNATSReadyTimeout) {
		srv.Shutdown()
		srv.WaitForShutdown()
		t.Fatal("embedded NATS server did not become ready")
	}

	fake := &conformanceWireServer{server: srv}
	t.Cleanup(fake.Close)

	return fake
}

func (s *conformanceWireServer) URL() string {
	return s.server.ClientURL()
}

func (s *conformanceWireServer) Close() {
	s.once.Do(func() {
		s.server.Shutdown()
		s.server.WaitForShutdown()
	})
}
