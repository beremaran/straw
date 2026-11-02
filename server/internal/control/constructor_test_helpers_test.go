package control

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
)

func testMetrics() *Metrics {
	return NewMetrics(prometheus.NewRegistry())
}

func testDispatcher(t *testing.T, opts RequestDispatcherOptions) *DefaultRequestDispatcher {
	t.Helper()
	if opts.ConfigCache == nil {
		opts.ConfigCache = NewConfigCache(config.NewSnapshot(1))
	}
	if opts.Workers == nil {
		opts.Workers = testRoutingCandidates{}
	}
	if opts.NATS == nil {
		opts.NATS = &natsx.Connection{}
	}
	if opts.InFlight == nil {
		opts.InFlight = NewInFlightRegistry()
	}
	if opts.Metrics == nil {
		opts.Metrics = testMetrics()
	}

	dispatcher, err := NewDefaultRequestDispatcher(opts)
	if err != nil {
		t.Fatal(err)
	}

	return dispatcher
}

func testRequestHandler(t *testing.T, maxBody, maxTimeout uint64, auth *Authenticator, dispatcher RequestDispatcher, cache *ConfigCache, receipts RequestReceiptPreparer) *RequestHandler {
	t.Helper()
	handler, err := NewRequestHandler(maxBody, maxTimeout, auth, dispatcher, cache, receipts)
	if err != nil {
		t.Fatal(err)
	}

	return handler
}

func testProxyHandler(t *testing.T, maxBody uint64, auth *Authenticator, raw RawResponseDispatcher, tunnels TunnelDispatcher) *ProxyHandler {
	t.Helper()
	handler, err := NewProxyHandler(maxBody, auth, raw, tunnels)
	if err != nil {
		t.Fatal(err)
	}

	return handler
}
