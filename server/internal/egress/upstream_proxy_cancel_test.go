package egress

import (
	"bufio"
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestUpstreamProxyConnectorCancellationClosesSocket(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer func() { _ = listener.Close() }()
	requestRead := make(chan struct{})
	socketClosed := make(chan struct{})
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		reader := bufio.NewReader(conn)
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		close(requestRead)
		_, _ = reader.ReadByte()
		close(socketClosed)
	}()

	profiles := resolveTestProfiles(t, "http://"+listener.Addr().String(), false)
	connector := newUpstreamProxyConnector(profiles, (&net.Dialer{}).DialContext, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan *executionError, 1)
	go func() {
		_, failure := connector.Open(ctx, testProxyInstruction(), "destination.test", 443)
		done <- failure
	}()
	select {
	case <-requestRead:
	case <-time.After(time.Second):
		t.Fatal("proxy did not receive CONNECT request")
	}
	cancel()

	select {
	case failure := <-done:
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_CANCELLED {
			t.Fatalf("cancellation failure = %#v, want cancelled", failure)
		}
	case <-time.After(time.Second):
		t.Fatal("connector did not return after cancellation")
	}
	select {
	case <-socketClosed:
	case <-time.After(time.Second):
		t.Fatal("connector cancellation did not close proxy socket")
	}
}

func TestUpstreamProxyConnectorMapsDeadlineAndDialFailure(t *testing.T) {
	t.Run("deadline", func(t *testing.T) {
		client, server := net.Pipe()
		defer func() { _ = server.Close() }()
		requestRead := make(chan struct{})
		go func() {
			request, err := http.ReadRequest(bufio.NewReader(server))
			if err == nil {
				_ = request.Body.Close()
				close(requestRead)
			}
		}()

		connector := newUpstreamProxyConnector(resolveTestProfiles(t, testUpstreamProxyEndpoint, false), func(context.Context, string, string) (net.Conn, error) {
			return client, nil
		}, nil)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, failure := connector.Open(ctx, testProxyInstruction(), "destination.test", 443)
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED || failure.timeoutType != strawpb.TimeoutType_TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT {
			t.Fatalf("deadline failure = %#v, want total timeout", failure)
		}
		select {
		case <-requestRead:
		default:
			t.Fatal("proxy did not receive CONNECT before deadline")
		}
	})

	t.Run("dial", func(t *testing.T) {
		var address string
		connector := newUpstreamProxyConnector(resolveTestProfiles(t, "http://configured.proxy:3128", false), func(_ context.Context, _, got string) (net.Conn, error) {
			address = got

			return nil, errors.New("dial failed")
		}, nil)
		_, failure := connector.Open(context.Background(), testProxyInstruction(), "destination.test", 443)
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE || failure.fact != upstreamProxyConnectFailedFact {
			t.Fatalf("dial failure = %#v, want upstream proxy connect failure", failure)
		}
		if address != "configured.proxy:3128" {
			t.Fatalf("dial address = %q, want configured endpoint only", address)
		}
	})
}
