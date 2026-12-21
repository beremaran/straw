package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/beremaran/straw/server/internal/config"
	"github.com/beremaran/straw/server/internal/control"
	"github.com/beremaran/straw/server/internal/natsx"
)

const defaultRoutePriority = 100

var errS3CredentialsRequired = errors.New("S3 credentials are required")

func runDeploymentControl(ctx context.Context, cfg config.ControlConfig, natsConn *natsx.Connection) error {
	state, instanceID, err := setupSharedRuntimeState(ctx, cfg, natsConn)
	if err != nil {
		return err
	}

	registry := control.NewDeploymentWorkerRegistry(control.DefaultWorkerTimings(), nil)
	if state != nil {
		registry = control.NewSharedWorkerRegistry(ctx, control.DefaultWorkerTimings(), nil, state, time.Duration(cfg.RuntimeState.WorkerTTLMS)*time.Millisecond)
	}

	configCache := newDeploymentConfigCache()
	registry.ApplySnapshot(configCache.Snapshot())

	err = control.SetupWorkerDiscoverySubscriptions(ctx, natsConn, registry)
	if err != nil {
		return fmt.Errorf("setup worker discovery: %w", err)
	}

	receipts, err := setupReceiptTransport(ctx, cfg)
	if err != nil {
		return err
	}

	metricsRegistry, metrics := newMetricsRegistry(registry, receipts)

	inflight := control.NewInFlightRegistry()

	var sticky control.StickyBackend

	if state != nil {
		inflight = control.NewSharedInFlightRegistry(state, instanceID, time.Duration(cfg.RuntimeState.RequestTTLMS)*time.Millisecond, natsConn)

		err = inflight.SetupRemoteCancellation(natsConn.Conn)
		if err != nil {
			return fmt.Errorf("setup HA request cancellation: %w", err)
		}

		sticky = control.NewSharedStickyBackend(state)
	}

	authenticator, err := newControlAuthenticator(cfg)
	if err != nil {
		return fmt.Errorf("setup authentication: %w", err)
	}

	requestHandler, proxyHandler, err := newControlHandlers(cfg, natsConn, configCache, registry, sticky, inflight, metrics, receipts, authenticator)
	if err != nil {
		return fmt.Errorf("setup control handlers: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/requests", requestHandler)

	err = registerReceiptHandlers(mux, receipts, authenticator)
	if err != nil {
		return err
	}

	err = setupConfiguredRuntimeAdmin(ctx, cfg, natsConn, configCache, registry, inflight, mux, authenticator)
	if err != nil {
		return err
	}

	return serveDeployment(ctx, cfg, proxyHandler.Wrap(mux), metricsRegistry, runtimeReadiness(state))
}
