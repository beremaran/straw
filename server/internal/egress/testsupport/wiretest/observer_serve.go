package wiretest

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strconv"
	"testing"
	"time"

	"golang.org/x/net/http2"
)

func (o *Observer) Port() (int, error) {
	_, port, err := net.SplitHostPort(o.listener.Addr().String())
	if err != nil {
		return 0, err
	}

	value, err := strconv.Atoi(port)
	if err != nil {
		return 0, fmt.Errorf("parse observer port %q: %w", port, err)
	}

	return value, nil
}

func (o *Observer) Wait(t testing.TB) Observation {
	t.Helper()

	select {
	case result := <-o.result:
		if result.err != nil {
			t.Fatalf("conformance observer: %v", result.err)
		}

		return result.observation
	case <-time.After(observerWaitTimeout):
		t.Fatal("conformance observer timed out")

		return Observation{}
	}
}

func (o *Observer) serve(connections int) {
	for range connections {
		o.serveConnection()
	}
}

func (o *Observer) serveConnection() {
	conn, err := o.listener.Accept()
	if err != nil {
		o.result <- observerResult{err: err}

		return
	}
	defer func() { _ = conn.Close() }()

	recorded := &recordingConn{Conn: conn}
	tlsConn := tls.Server(recorded, o.config)

	err = tlsConn.HandshakeContext(context.Background())
	if err != nil {
		o.result <- observerResult{err: fmt.Errorf("TLS handshake: %w", err)}

		return
	}

	_ = tlsConn.SetDeadline(time.Now().Add(observerIOTimeout))

	o.mu.Lock()
	helloInfo := cloneClientHelloInfo(o.clientHello)
	o.mu.Unlock()

	if helloInfo == nil {
		o.result <- observerResult{err: errClientHelloNotCaptured}

		return
	}

	hello, err := ParseClientHello(recorded.Bytes())
	if err != nil {
		o.result <- observerResult{err: fmt.Errorf("parse ClientHello: %w", err)}

		return
	}

	observation := Observation{
		Hello:      hello,
		ServerName: helloInfo.ServerName,
		Protocol:   tlsConn.ConnectionState().NegotiatedProtocol,
	}

	if observation.Protocol == http2.NextProtoTLS {
		err = o.observeHTTP2(tlsConn, &observation)
	} else {
		err = observeHTTP1(tlsConn)
	}

	o.result <- observerResult{observation: observation, err: err}
}
