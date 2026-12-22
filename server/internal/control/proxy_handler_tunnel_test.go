package control

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func TestProxyHandlerEstablishesConnectTunnel(t *testing.T) {
	t.Parallel()

	server, client := net.Pipe()
	defer func() { _ = client.Close() }()

	dispatcher := &proxyDispatcherStub{tunnelFn: func(_ context.Context, _ DispatchInput, rw io.ReadWriter) (SuccessResponse, *PipelineError) {
		buf := make([]byte, 4)

		_, err := io.ReadFull(rw, buf)
		if err != nil {
			t.Errorf("read tunneled request: %v", err)

			return SuccessResponse{}, &PipelineError{Code: Cancelled}
		}

		_, err = rw.Write([]byte("pong"))
		if err != nil {
			t.Errorf("write tunneled response: %v", err)
		}

		return SuccessResponse{Status: http.StatusOK}, nil
	}}
	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodConnect, "http://"+proxyTestAuthority, nil)
	req.Host = proxyTestAuthority
	req.Header.Set("Proxy-Authorization", "Bearer secret")
	req.Header.Set("X-Straw-Route-Country", "au")
	req.Header.Set("X-Straw-Route-Tags", "datacenter")

	_, verr := handler.validateConnectRequest(req)
	if verr != nil {
		t.Fatalf("validateConnectRequest() error = %v (URL=%#v Host=%q)", verr, req.URL, req.Host)
	}
	w := &hijackResponseWriter{conn: server, header: make(http.Header)}
	done := make(chan struct{})
	go func() {
		handler.ServeHTTP(w, req)
		close(done)
	}()

	_, err := client.Write([]byte("ping"))
	if err != nil {
		t.Fatal(err)
	}
	response := make([]byte, 4)

	_, err = io.ReadFull(client, response)
	if err != nil {
		t.Fatal(err)
	}
	if string(response) != "pong" {
		t.Fatalf("tunnel response = %q, want pong", response)
	}

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("CONNECT handler did not return")
	}
	if dispatcher.tunnel.Request.IngressType != IngressTypeConnect || dispatcher.tunnel.Request.URL.String() != "connect://example.com:443" {
		t.Fatalf("tunnel request = %#v", dispatcher.tunnel.Request)
	}
	if len(dispatcher.tunnel.Request.Headers) != 0 || dispatcher.tunnel.Request.Fingerprint != "" {
		t.Fatalf("CONNECT forwarded decoded controls: headers=%v fingerprint=%q", dispatcher.tunnel.Request.Headers, dispatcher.tunnel.Request.Fingerprint)
	}
	if dispatcher.tunnel.Request.Routing.Country != "AU" || len(dispatcher.tunnel.Request.Routing.Tags) != 1 {
		t.Fatalf("tunnel routing hints = %+v", dispatcher.tunnel.Request.Routing)
	}
}

func TestProxyHandlerEstablishesConnectTunnelWithBasicAuth(t *testing.T) {
	t.Parallel()

	server, client := net.Pipe()
	defer func() { _ = client.Close() }()

	dispatcher := &proxyDispatcherStub{tunnelFn: func(_ context.Context, _ DispatchInput, rw io.ReadWriter) (SuccessResponse, *PipelineError) {
		buf := make([]byte, 4)
		if _, err := io.ReadFull(rw, buf); err != nil {
			t.Errorf("read tunneled request: %v", err)
			return SuccessResponse{}, &PipelineError{Code: Cancelled}
		}
		if _, err := rw.Write([]byte("pong")); err != nil {
			t.Errorf("write tunneled response: %v", err)
		}
		return SuccessResponse{Status: http.StatusOK}, nil
	}}
	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodConnect, "http://"+proxyTestAuthority, nil)
	req.Host = proxyTestAuthority
	req.Header.Set("Proxy-Authorization", basicProxyHeader("anyuser", "secret"))

	w := &hijackResponseWriter{conn: server, header: make(http.Header)}
	done := make(chan struct{})
	go func() {
		handler.ServeHTTP(w, req)
		close(done)
	}()

	if _, err := client.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	response := make([]byte, 4)
	if _, err := io.ReadFull(client, response); err != nil {
		t.Fatal(err)
	}
	if string(response) != "pong" {
		t.Fatalf("tunnel response = %q, want pong", response)
	}

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("CONNECT handler did not return")
	}
	if dispatcher.tunnel.Request.IngressType != IngressTypeConnect || dispatcher.tunnel.Request.URL.String() != "connect://example.com:443" {
		t.Fatalf("tunnel request = %#v", dispatcher.tunnel.Request)
	}
}

func TestTunnelStreamWritesHandshakeAndCreditsDeliveredBytes(t *testing.T) {
	t.Parallel()

	dispatcher := testDispatcher(t, RequestDispatcherOptions{})
	var client bytes.Buffer
	state := newResponseStreamState(dispatcher, RouteOutcome{}, time.Now().Add(time.Minute), "", DispatchInput{}, 1, nil)
	state.validator = egressproto.NewStreamValidator(16, time.Second, time.Now)
	state.result.status = http.StatusOK
	sink := tunnelResponseSink{rw: &client}
	state.sink = &sink

	frames := make(chan *strawpb.StreamFrame, 5)
	for _, frame := range []*strawpb.StreamFrame{
		{StreamSeq: 1, Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{TargetHost: "example.com", TargetPort: 443}}},
		{StreamSeq: 2, Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{Status: http.StatusOK}}},
		{StreamSeq: 3, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: 0, Data: []byte("hello")}}},
		{StreamSeq: 4, Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: 5, Data: []byte(strings.Repeat("x", 16))}}},
		{StreamSeq: 5, Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}},
	} {
		frames <- frame
	}
	close(frames)
	committed, perr := state.run(context.Background(), frames)
	if perr != nil || !committed {
		t.Fatalf("stream result committed=%v error=%v", committed, perr)
	}

	if got := client.String(); got != "HTTP/1.1 200 Connection Established\r\n\r\nhello"+strings.Repeat("x", 16) {
		t.Fatalf("client bytes = %q", got)
	}
	if state.result.status != http.StatusOK || state.result.size != 21 {
		t.Fatalf("result=%+v", state.result)
	}
}
