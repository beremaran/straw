package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/control"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

func registerReceiptHandlers(mux *http.ServeMux, receipts *receipt.Service, token string) error {
	if receipts == nil {
		return nil
	}

	receiptHandler, err := control.NewReceiptHandler(receipts, control.NewDeploymentAuthenticator(token))
	if err != nil {
		return fmt.Errorf("setup receipt handler: %w", err)
	}

	receiptHandler.Register(mux)

	return nil
}

func setupConfiguredRuntimeAdmin(ctx context.Context, cfg config.ControlConfig, natsConn *natsx.Connection, configCache *control.ConfigCache, registry *control.WorkerRegistry, inflight *control.InFlightRegistry, mux *http.ServeMux) error {
	if !cfg.RuntimeAdmin.Enabled {
		return nil
	}

	return setupRuntimeAdmin(ctx, cfg, natsConn, configCache, registry, inflight, mux)
}

func newMetricsRegistry(registry *control.WorkerRegistry, receipts *receipt.Service) (*prometheus.Registry, *control.Metrics) {
	metricsRegistry := prometheus.NewRegistry()
	metrics := control.NewMetrics(metricsRegistry)
	control.RegisterWorkerCollector(metricsRegistry, registry)

	if receipts != nil {
		control.RegisterReceiptCollector(metricsRegistry, receipts)
	}

	return metricsRegistry, metrics
}

func runtimeReadiness(state control.RuntimeState) func(context.Context) bool {
	if state == nil {
		return nil
	}

	return func(parent context.Context) bool {
		ctx, cancel := context.WithTimeout(parent, time.Second)
		defer cancel()

		return state.Ping(ctx) == nil
	}
}

func newControlHandlers(cfg config.ControlConfig, natsConn *natsx.Connection, configCache *control.ConfigCache, registry *control.WorkerRegistry, sticky control.StickyBackend, inflight *control.InFlightRegistry, metrics *control.Metrics, receipts *receipt.Service, token string) (http.Handler, *control.ProxyHandler, error) {
	authenticator := control.NewDeploymentAuthenticator(token)

	dispatcher, err := control.NewDefaultRequestDispatcher(control.RequestDispatcherOptions{
		ConfigCache: configCache, Workers: registry, Sticky: sticky, NATS: natsConn,
		MaxInlineResponseBodyBytes: cfg.Request.MaxInlineResponseBodyBytes,
		MaxFrameDataBytes:          cfg.Transport.MaxFrameDataBytes, MaxTimeoutMs: cfg.Request.MaxTimeoutMs,
		InFlight: inflight, Metrics: metrics,
		Receipts: receipts,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create request dispatcher: %w", err)
	}

	requestHandler, err := control.NewRequestHandler(cfg.Request.MaxInlineRequestBodyBytes, cfg.Request.MaxTimeoutMs, authenticator, dispatcher, configCache, receipts)
	if err != nil {
		return nil, nil, fmt.Errorf("create REST request handler: %w", err)
	}

	proxyHandler, err := control.NewProxyHandler(cfg.Request.MaxInlineRequestBodyBytes, authenticator, dispatcher, dispatcher)
	if err != nil {
		return nil, nil, fmt.Errorf("create proxy handler: %w", err)
	}

	return requestHandler, proxyHandler, nil
}
