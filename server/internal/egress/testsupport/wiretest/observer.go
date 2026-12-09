package wiretest

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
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

type Setting struct {
	ID    string `json:"id"`
	Value uint32 `json:"value"`
}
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
