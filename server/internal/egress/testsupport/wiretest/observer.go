package wiretest

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

const (
	observerWaitTimeout = 2 * time.Second
	observerIOTimeout   = 2 * time.Second
	maxHPACKTableSize   = 64 << 10
)

var (
	errClientHelloNotCaptured = errors.New("TLS observer did not capture ClientHello")
	errInvalidClientPreface   = errors.New("invalid HTTP/2 client preface")
)

// Setting is one HTTP/2 setting sent by the observed client.
type Setting struct {
	ID    string `json:"id"`
	Value uint32 `json:"value"`
}

// Observation contains the normalized TLS and HTTP/2 details captured from a client.
type Observation struct {
	Hello                  ClientHello
	ServerName             string
	Protocol               string
	Settings               []Setting
	ConnectionWindow       uint32
	PseudoHeaderOrder      []string
	ApplicationHeaderOrder []string
	PrioritySeen           bool
}

// Observer captures a client handshake and its first HTTP request on a local listener.
type Observer struct {
	listener    net.Listener
	config      *tls.Config
	result      chan observerResult
	mu          sync.Mutex
	clientHello *tls.ClientHelloInfo
}

type observerResult struct {
	observation Observation
	err         error
}

// NewObserver starts a local TLS observer for the requested number of connections.
func NewObserver(t testing.TB, connections int, nextProtos []string) *Observer {
	t.Helper()

	certificateSource := httptest.NewUnstartedServer(nil)
	certificateSource.EnableHTTP2 = true
	certificateSource.StartTLS()
	config := certificateSource.TLS.Clone()
	certificateSource.Close()

	config.NextProtos = nextProtos

	observer := &Observer{
		result: make(chan observerResult, connections),
	}
	config.GetConfigForClient = func(info *tls.ClientHelloInfo) (*tls.Config, error) {
		observer.mu.Lock()
		observer.clientHello = cloneClientHelloInfo(info)
		observer.mu.Unlock()

		return nil, nil
	}
	observer.config = config

	listenConfig := net.ListenConfig{}

	listener, err := listenConfig.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for conformance observer: %v", err)
	}

	observer.listener = listener

	t.Cleanup(func() { _ = observer.listener.Close() })

	go observer.serve(connections)

	return observer
}

// Port returns the observer's local TCP port.
func (o *Observer) Port() int {
	_, port, err := net.SplitHostPort(o.listener.Addr().String())
	if err != nil {
		panic(err)
	}

	var value int

	_, err = fmt.Sscanf(port, "%d", &value)
	if err != nil {
		panic(err)
	}

	return value
}

// Wait returns the next captured observation or fails the test on timeout or observer error.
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

func (o *Observer) observeHTTP2(conn net.Conn, observation *Observation) error {
	reader := bufio.NewReader(conn)
	preface := make([]byte, len(http2.ClientPreface))

	_, err := io.ReadFull(reader, preface)
	if err != nil {
		return fmt.Errorf("read client preface: %w", err)
	}

	if string(preface) != http2.ClientPreface {
		return fmt.Errorf("%w: %q", errInvalidClientPreface, preface)
	}

	framer := http2.NewFramer(conn, reader)
	framer.ReadMetaHeaders = hpack.NewDecoder(maxHPACKTableSize, nil)

	err = framer.WriteSettings()
	if err != nil {
		return fmt.Errorf("write server settings: %w", err)
	}

	for {
		frame, err := framer.ReadFrame()
		if err != nil {
			return fmt.Errorf("read HTTP/2 frame: %w", err)
		}

		done, err := observeHTTP2Frame(framer, frame, observation)
		if err != nil {
			return err
		}

		if done {
			return nil
		}
	}
}

func observeHTTP2Frame(framer *http2.Framer, frame http2.Frame, observation *Observation) (bool, error) {
	switch frame := frame.(type) {
	case *http2.SettingsFrame:
		return false, observeSettingsFrame(framer, frame, observation)
	case *http2.WindowUpdateFrame:
		if frame.StreamID == 0 {
			observation.ConnectionWindow = frame.Increment
		}
	case *http2.PriorityFrame:
		observation.PrioritySeen = true
	case *http2.MetaHeadersFrame:
		return true, observeRequestHeaders(framer, frame, observation)
	}

	return false, nil
}

func observeSettingsFrame(framer *http2.Framer, frame *http2.SettingsFrame, observation *Observation) error {
	if frame.IsAck() {
		return nil
	}

	for index := 0; index < frame.NumSettings(); index++ {
		setting := frame.Setting(index)
		observation.Settings = append(observation.Settings, Setting{ID: setting.ID.String(), Value: setting.Val})
	}

	err := framer.WriteSettingsAck()
	if err != nil {
		return fmt.Errorf("write settings ACK: %w", err)
	}

	return nil
}

func observeRequestHeaders(framer *http2.Framer, frame *http2.MetaHeadersFrame, observation *Observation) error {
	for _, field := range frame.Fields {
		if strings.HasPrefix(field.Name, ":") {
			observation.PseudoHeaderOrder = append(observation.PseudoHeaderOrder, field.Name)
		} else {
			observation.ApplicationHeaderOrder = append(observation.ApplicationHeaderOrder, field.Name)
		}
	}

	return writeHTTP2Response(framer, frame.StreamID)
}

func writeHTTP2Response(framer *http2.Framer, streamID uint32) error {
	var block bytes.Buffer

	encoder := hpack.NewEncoder(&block)
	for _, field := range []hpack.HeaderField{
		{Name: ":status", Value: "200"},
		{Name: "content-length", Value: "2"},
	} {
		err := encoder.WriteField(field)
		if err != nil {
			return fmt.Errorf("encode response header: %w", err)
		}
	}

	err := framer.WriteHeaders(http2.HeadersFrameParam{
		StreamID:      streamID,
		BlockFragment: block.Bytes(),
		EndHeaders:    true,
	})
	if err != nil {
		return fmt.Errorf("write response headers: %w", err)
	}

	err = framer.WriteData(streamID, true, []byte("ok"))
	if err != nil {
		return fmt.Errorf("write response body: %w", err)
	}

	return nil
}

func observeHTTP1(conn net.Conn) error {
	request, err := http.ReadRequest(bufio.NewReader(conn))
	if err != nil {
		return fmt.Errorf("read HTTP/1.1 request: %w", err)
	}

	_ = request.Body.Close()

	_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
	if err != nil {
		return fmt.Errorf("write HTTP/1.1 response: %w", err)
	}

	return nil
}

type recordingConn struct {
	net.Conn
	mu   sync.Mutex
	read bytes.Buffer
}

func (c *recordingConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.mu.Lock()
		_, _ = c.read.Write(p[:n])
		c.mu.Unlock()
	}

	if err != nil {
		return n, fmt.Errorf("read recorded connection: %w", err)
	}

	return n, nil
}

func (c *recordingConn) Bytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.read.Bytes())
}

func cloneClientHelloInfo(info *tls.ClientHelloInfo) *tls.ClientHelloInfo {
	if info == nil {
		return nil
	}

	clone := *info
	clone.CipherSuites = slices.Clone(info.CipherSuites)
	clone.SupportedCurves = slices.Clone(info.SupportedCurves)
	clone.SupportedPoints = slices.Clone(info.SupportedPoints)
	clone.SignatureSchemes = slices.Clone(info.SignatureSchemes)
	clone.SupportedProtos = slices.Clone(info.SupportedProtos)
	clone.SupportedVersions = slices.Clone(info.SupportedVersions)
	clone.Extensions = slices.Clone(info.Extensions)

	return &clone
}
