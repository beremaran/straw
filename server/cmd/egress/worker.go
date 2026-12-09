package main

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	internalegress "git.kwilabs.net/straw/straw-monorepo/server/internal/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

func buildCapabilities(cfg config.EgressConfig) sdkegress.Capabilities {
	allowedPools := make([]*strawpb.RegisterRequest_PoolRef, 0, len(cfg.Capabilities.AllowedPools))
	for _, pool := range cfg.Capabilities.AllowedPools {
		allowedPools = append(allowedPools, &strawpb.RegisterRequest_PoolRef{
			DeploymentId:    pool.DeploymentID,
			PoolId:          pool.PoolID,
			UpstreamProxyId: pool.UpstreamProxyID,
		})
	}

	return sdkegress.Capabilities{
		MaxConcurrency:               cfg.Capabilities.MaxConcurrency,
		AllowedPools:                 allowedPools,
		Tags:                         cfg.Capabilities.Tags,
		Countries:                    cfg.Capabilities.Countries,
		Regions:                      cfg.Capabilities.Regions,
		IPTypes:                      cfg.Capabilities.IPTypes,
		SupportedIngressModes:        cfg.Capabilities.SupportedIngressModes,
		SupportedFingerprintProfiles: internalegress.SupportedFingerprintProfiles(),
	}
}

func newMetricsRegistry(ready *atomic.Bool, sessions *internalegress.SessionTracker) (*prometheus.Registry, *internalegress.Metrics) {
	metricsRegistry := prometheus.NewRegistry()
	metrics := internalegress.NewMetrics(metricsRegistry)

	internalegress.RegisterReadinessCollector(metricsRegistry, ready)
	internalegress.RegisterSessionCollector(metricsRegistry, sessions)

	return metricsRegistry, metrics
}

func runWorker(ctx context.Context, natsConn *natsx.Connection, cfg config.EgressConfig, upstreamProfiles map[string]upstreamproxy.Profile) error {
	upstreamPools := make(map[string]string)

	for _, pool := range cfg.Capabilities.AllowedPools {
		if pool.UpstreamProxyID != "" {
			upstreamPools[pool.PoolID] = pool.UpstreamProxyID
		}
	}

	id := sdkegress.Identity{
		WorkerID:     cfg.WorkerID,
		ExecutorType: "egress",
	}

	caps := buildCapabilities(cfg)

	heartbeatInterval := time.Duration(cfg.HeartbeatIntervalMs) * time.Millisecond

	ready := &atomic.Bool{}
	sessions := internalegress.NewSessionTracker(ready)
	metricsRegistry, metrics := newMetricsRegistry(ready, sessions)

	internalegress.RegisterNATSErrorHandlers(natsConn, metrics)

	pool := cfg.UpstreamConnectionPool
	executor := internalegress.NewExecutor(internalegress.ExecutorOptions{
		HTTP2Enabled:     cfg.HTTP2.Enabled,
		FallbackCacheTTL: time.Duration(cfg.HTTP2.FallbackCacheTTLMS) * time.Millisecond,
		Pool: internalegress.UpstreamConnectionPoolOptions{
			Enabled:             pool.Enabled,
			MaxIdleConnsPerHost: pool.MaxIdleConnsPerHost,
			IdleTimeout:         time.Duration(pool.IdleTimeoutMS) * time.Millisecond,
			MaxLifetime:         time.Duration(pool.MaxLifetimeMS) * time.Millisecond,
		},
		Metrics:               metrics,
		UpstreamProxyProfiles: upstreamProfiles,
		UpstreamProxyPools:    upstreamPools,
	})

	stopHealth := serveHealthHTTP(ctx, cfg, ready, metricsRegistry)
	defer stopHealth()

	slog.Info("starting run loop", "worker_id", cfg.WorkerID, "heartbeat_interval", heartbeatInterval.String())

	err := runSDKWorker(ctx, natsConn, id, caps, executor, heartbeatInterval, ready, sessions)
	if err != nil {
		return fmt.Errorf("egress run loop: %w", err)
	}

	return nil
}

var runSDKWorker = func(ctx context.Context, natsConn *natsx.Connection, id sdkegress.Identity, caps sdkegress.Capabilities, executor *internalegress.Executor, heartbeatInterval time.Duration, ready *atomic.Bool, sessions *internalegress.SessionTracker) error {
	return sdkegress.Run(ctx, natsConn, id, caps, heartbeatInterval, ready, func(sessionID string, maxConcurrency uint32) (sdkegress.AssignmentServer, error) {
		worker, err := internalegress.NewWorker(natsConn, internalegress.Identity(id), executor, sessionID, maxConcurrency)
		if err != nil {
			return nil, fmt.Errorf("new session worker: %w", err)
		}

		sessions.Track(worker, maxConcurrency)

		return worker, nil
	})
}
