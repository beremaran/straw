package egress

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

type countingResolver struct {
	lookups atomic.Int32
}

func (r *countingResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	r.lookups.Add(1)

	return nil, errors.New("remote target must not be resolved locally")
}

func (r *countingResolver) LookupCNAME(context.Context, string) ([]string, error) {
	r.lookups.Add(1)

	return nil, errors.New("remote target CNAME must not be resolved locally")
}

type connectRequestObservation struct {
	authority     string
	host          string
	authorization string
}

func startStaticResponseProxy(t *testing.T, response string) (string, <-chan connectRequestObservation, func()) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	requests := make(chan connectRequestObservation, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		request, readErr := http.ReadRequest(bufio.NewReader(conn))
		if readErr != nil {
			return
		}
		requests <- connectRequestObservation{authority: request.RequestURI, host: request.Host, authorization: request.Header.Get("Proxy-Authorization")}
		_, _ = io.WriteString(conn, response)
	}()

	return "http://" + listener.Addr().String(), requests, func() { _ = listener.Close() }
}

func startForwardingConnectProxy(t *testing.T, destination string, useTLS bool) (*httptest.Server, chan connectRequestObservation) {
	t.Helper()
	observations := make(chan connectRequestObservation, 16)
	proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		observations <- connectRequestObservation{authority: request.RequestURI, host: request.Host, authorization: request.Header.Get("Proxy-Authorization")}
		upstream, err := (&net.Dialer{}).DialContext(request.Context(), "tcp", destination)
		if err != nil {
			http.Error(w, "connect failed", http.StatusBadGateway)

			return
		}
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			_ = upstream.Close()
			http.Error(w, "hijacking unavailable", http.StatusInternalServerError)

			return
		}
		client, buffered, err := hijacker.Hijack()
		if err != nil {
			_ = upstream.Close()

			return
		}

		_, err = buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
		if err != nil {
			_ = client.Close()
			_ = upstream.Close()

			return
		}

		err = buffered.Flush()
		if err != nil {
			_ = client.Close()
			_ = upstream.Close()

			return
		}
		go func() {
			_, _ = io.Copy(upstream, client)
			_ = upstream.Close()
		}()
		_, _ = io.Copy(client, upstream)
		_ = client.Close()
	}))
	proxy.Config.ErrorLog = log.New(io.Discard, "", 0)
	if useTLS {
		proxy.StartTLS()
	} else {
		proxy.Start()
	}

	return proxy, observations
}

func startEchoServer(t *testing.T) (string, func()) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = io.Copy(conn, conn)
	}()

	return listener.Addr().String(), func() { _ = listener.Close() }
}
