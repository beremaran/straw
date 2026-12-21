package control

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/beremaran/straw/server/internal/natsx"
	"github.com/beremaran/straw/server/internal/testutil"
)

func TestStackE2ERawTunnelThroughRealEgressWorker(t *testing.T) {
	t.Parallel()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		buf := make([]byte, 4)
		if _, readErr := io.ReadFull(conn, buf); readErr != nil {
			return
		}
		_, _ = conn.Write(buf)
	}()

	natsServer := testutil.NewFakeNATSServer(t, 1<<20)
	conn, err := natsx.Connect(natsx.ConnectOptions{
		Servers:           []string{natsServer.URL()},
		ReconnectAttempts: 10,
		ReconnectWait:     25 * time.Millisecond,
		PingInterval:      100 * time.Millisecond,
		MaxPingFailures:   1,
	})
	if err != nil {
		t.Fatalf("connect fake NATS: %v", err)
	}
	defer conn.Close()

	dispatcher := testDispatcher(t, RequestDispatcherOptions{
		ConfigCache:  NewConfigCache(e2ESnapshot("tunnel-pool")),
		Workers:      testRoutingCandidates{"tunnel-pool": {e2ECandidate(t, "tunnel-pool", "tunnel-worker", IngressTypeConnect)}},
		NATS:         conn,
		MaxTimeoutMs: 5000,
	})
	startE2EWorker(t, conn, "tunnel-worker")

	serverEnd, clientEnd := net.Pipe()
	defer func() { _ = serverEnd.Close() }()
	defer func() { _ = clientEnd.Close() }()

	type tunnelResult struct {
		response SuccessResponse
		perr     *PipelineError
	}
	resultCh := make(chan tunnelResult, 1)
	go func() {
		response, perr := dispatcher.DispatchTunnel(context.Background(), DispatchInput{
			RequestID: "tunnel-e2e-request",
			Request: &ValidatedRequest{
				Method:        http.MethodConnect,
				URL:           &url.URL{Scheme: IngressTypeConnect, Host: listener.Addr().String()},
				IngressType:   IngressTypeConnect,
				BodySizeBytes: -1,
			},
		}, serverEnd)
		resultCh <- tunnelResult{response: response, perr: perr}
	}()

	reader := bufio.NewReader(clientEnd)
	for {
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			t.Fatalf("read tunnel handshake: %v", readErr)
		}
		if line == "\r\n" {
			break
		}
		if line != "HTTP/1.1 200 Connection Established\r\n" {
			t.Fatalf("tunnel handshake line = %q, want establishment line", line)
		}
	}
	if _, err := clientEnd.Write([]byte("ping")); err != nil {
		t.Fatalf("write tunneled bytes: %v", err)
	}
	response := make([]byte, 4)
	if _, err := io.ReadFull(reader, response); err != nil {
		t.Fatalf("read tunneled response: %v", err)
	}
	if string(response) != "ping" {
		t.Fatalf("tunneled response = %q, want ping echoed by destination", response)
	}
	_ = clientEnd.Close()

	select {
	case result := <-resultCh:
		if result.perr != nil {
			t.Fatalf("DispatchTunnel perr = %+v, want nil", result.perr)
		}
		if result.response.Status != http.StatusOK {
			t.Fatalf("DispatchTunnel status = %d, want 200", result.response.Status)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("DispatchTunnel did not return after client close")
	}
}
