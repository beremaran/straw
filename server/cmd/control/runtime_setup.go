package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/beremaran/straw/server/internal/config"
	"github.com/beremaran/straw/server/internal/control"
	"github.com/beremaran/straw/server/internal/natsx"
	"github.com/beremaran/straw/server/internal/receipt"
)

func newControlAuthenticator(cfg config.ControlConfig) (*control.Authenticator, error) {
	if cfg.RuntimeAdmin.Enabled {
		return control.NewDeploymentAndAdminAuthenticator(config.AuthToken(), os.Getenv(cfg.RuntimeAdmin.TokenEnv))
	}

	return control.NewDeploymentAuthenticator(config.AuthToken())
}

func registerReceiptHandlers(mux *http.ServeMux, receipts *receipt.Service, authenticator *control.Authenticator) error {
	if receipts == nil {
		return nil
	}

	receiptHandler, err := control.NewReceiptHandler(receipts, authenticator)
	if err != nil {
		return fmt.Errorf("setup receipt handler: %w", err)
	}

	receiptHandler.Register(mux)

	return nil
}

func setupConfiguredRuntimeAdmin(ctx context.Context, cfg config.ControlConfig, natsConn *natsx.Connection, configCache *control.ConfigCache, registry *control.WorkerRegistry, inflight *control.InFlightRegistry, mux *http.ServeMux, authenticator *control.Authenticator) error {
	if !cfg.RuntimeAdmin.Enabled {
		return nil
	}

	return setupRuntimeAdmin(ctx, cfg, natsConn, configCache, registry, inflight, mux, authenticator)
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

func newControlHandlers(cfg config.ControlConfig, natsConn *natsx.Connection, configCache *control.ConfigCache, registry *control.WorkerRegistry, sticky control.StickyBackend, inflight *control.InFlightRegistry, metrics *control.Metrics, receipts *receipt.Service, authenticator *control.Authenticator) (http.Handler, *control.ProxyHandler, error) {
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
