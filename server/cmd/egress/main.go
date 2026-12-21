package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	sdkegress "github.com/beremaran/straw/sdks/go/egress"
	"github.com/beremaran/straw/server/internal/cmdshared"
	"github.com/beremaran/straw/server/internal/config"
	"github.com/beremaran/straw/server/internal/logging"
	"github.com/beremaran/straw/server/internal/natsx"
	"github.com/beremaran/straw/server/internal/upstreamproxy"
)

const (
	readHeaderTimeout     = 5 * time.Second
	healthShutdownTimeout = 5 * time.Second
)

func main() {
	slog.SetDefault(logging.New("egress"))

	err := run()
	if err != nil {
		slog.Error("egress failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	egressConfig, healthcheck, err := loadEgressConfig()
	if err != nil {
		return err
	}

	upstreamProfiles, err := upstreamproxy.Resolve(egressConfig.UpstreamProxies, upstreamproxy.Capabilities{
		Countries: egressConfig.Capabilities.Countries,
		Regions:   egressConfig.Capabilities.Regions,
		IPTypes:   egressConfig.Capabilities.IPTypes,
	})
	if err != nil {
		return fmt.Errorf("resolve upstream proxy profiles: %w", err)
	}

	if healthcheck {
		return cmdshared.RunHealthcheck(egressConfig.HealthPort)
	}

	err = sdkegress.ValidateServers(egressConfig.NATS.Servers)
	if err != nil {
		return fmt.Errorf("validate nats servers: %w", err)
	}

	natsConn, err := natsx.Connect(natsx.ConnectOptions{
		Servers:             egressConfig.NATS.Servers,
		UserCredentialsFile: egressConfig.NATS.UserCredentialsFile,
		Username:            os.Getenv(egressConfig.NATS.UsernameEnv),
		Password:            os.Getenv(egressConfig.NATS.PasswordEnv),
		ReconnectAttempts:   egressConfig.NATS.ReconnectAttempts,
		ReconnectWait:       time.Duration(egressConfig.NATS.ReconnectWaitMS) * time.Millisecond,
		PingInterval:        time.Duration(egressConfig.NATS.PingIntervalMS) * time.Millisecond,
		MaxPingFailures:     egressConfig.NATS.MaxPingFailures,
	})
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	defer func() {
		drainErr := natsConn.Drain()
		if drainErr != nil {
			slog.Warn("drain nats connection failed", "error", drainErr)
		}
	}()

	slog.Info("connected to nats", "url", natsConn.ConnectedUrlRedacted())

	return runWorker(ctx, natsConn, egressConfig, upstreamProfiles)
}

func loadEgressConfig() (config.EgressConfig, bool, error) {
	configPath, healthcheck := cmdshared.ParseFlags()

	if configPath == "" {
		return config.DefaultEgress(), healthcheck, nil
	}

	egressConfig, err := config.LoadEgress(configPath)
	if err != nil {
		return config.EgressConfig{}, false, fmt.Errorf("load egress config: %w", err)
	}

	return egressConfig, healthcheck, nil
}

func serveHealthHTTP(ctx context.Context, cfg config.EgressConfig, ready *atomic.Bool, reg *prometheus.Registry) func() {
	addr := fmt.Sprintf(":%d", cfg.HealthPort)
	server := &http.Server{Addr: addr, Handler: cmdshared.HealthMux(ready, reg, nil), ReadHeaderTimeout: readHeaderTimeout}

	go func() {
		serveErr := server.ListenAndServe()
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			slog.Error("health server failed", "error", serveErr)
		}
	}()

	slog.Info("health listening", "addr", addr)

	return func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), healthShutdownTimeout)
		defer cancel()

		shutdownErr := server.Shutdown(shutdownCtx)
		if shutdownErr != nil {
			slog.Error("shutdown health server failed", "error", shutdownErr)
		}
	}
}
