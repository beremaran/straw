package natsx

import (
	"fmt"
	"testing"
	"time"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/testutil"
)

func TestConnectAndVerifyMaxPayload(t *testing.T) {
	t.Parallel()

	server := testutil.NewFakeNATSServer(t, 2_000_000)

	conn, err := Connect(ConnectOptions{
		ReconnectAttempts: 10,
		Servers:           []string{server.URL()},
		ReconnectWait:     10 * time.Millisecond,
		PingInterval:      100 * time.Millisecond,
		MaxPingFailures:   1,
	})
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	t.Cleanup(func() {
		conn.Close()
	})

	err = waitForCondition(2*time.Second, func() bool { return conn.IsConnected() })
	if err != nil {
		t.Fatal(err)
	}

	if got := conn.ConnectedUrl(); got != server.URL() {
		t.Fatalf("ConnectedUrl() = %q, want %q", got, server.URL())
	}

	err = ValidateConnectedMaxPayload(conn, 1_048_576, 1_000_000, 1_000_000)
	if err != nil {
		t.Fatalf("ValidateConnectedMaxPayload() error = %v", err)
	}
}

func TestConnectReconnects(t *testing.T) {
	t.Parallel()

	first := testutil.NewFakeNATSServer(t, 2_000_000)
	second := testutil.NewFakeNATSServer(t, 2_000_000)

	conn, err := Connect(ConnectOptions{
		ReconnectAttempts: 10,
		Servers:           []string{first.URL(), second.URL()},
		ReconnectWait:     25 * time.Millisecond,
		PingInterval:      100 * time.Millisecond,
		MaxPingFailures:   1,
	})
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	t.Cleanup(func() {
		conn.Close()
	})

	err = waitForCondition(2*time.Second, func() bool { return conn.ConnectedUrl() == first.URL() })
	if err != nil {
		t.Fatal(err)
	}

	first.Close()

	err = waitForCondition(5*time.Second, func() bool { return conn.ConnectedUrl() == second.URL() })
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateConnectedMaxPayloadRejectsSmallServerLimit(t *testing.T) {
	t.Parallel()

	server := testutil.NewFakeNATSServer(t, 1_100_000)

	conn, err := Connect(ConnectOptions{
		ReconnectAttempts: 10,
		Servers:           []string{server.URL()},
		ReconnectWait:     10 * time.Millisecond,
		PingInterval:      100 * time.Millisecond,
		MaxPingFailures:   1,
	})
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	t.Cleanup(func() {
		conn.Close()
	})

	err = ValidateConnectedMaxPayload(conn, 1_048_576, 1_000_000, 1_000_000)
	if err == nil {
		t.Fatal("ValidateConnectedMaxPayload() = nil, want error")
	}
}

func TestConnectionDrain(t *testing.T) {
	t.Parallel()

	server := testutil.NewFakeNATSServer(t, 2_000_000)

	conn, err := Connect(ConnectOptions{
		ReconnectAttempts: 10,
		Servers:           []string{server.URL()},
		ReconnectWait:     10 * time.Millisecond,
		PingInterval:      100 * time.Millisecond,
		MaxPingFailures:   1,
	})
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	err = conn.Drain()
	if err != nil {
		t.Fatalf("Drain() error = %v", err)
	}

	err = waitForCondition(2*time.Second, func() bool { return conn.IsClosed() })
	if err != nil {
		t.Fatal(err)
	}
}

func waitForCondition(timeout time.Duration, fn func() bool) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}

	return fmt.Errorf("condition not met within %s", timeout)
}
