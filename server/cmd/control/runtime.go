package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/control"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/fingerprint"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/objectstore"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

const defaultRoutePriority = 100

var errS3CredentialsRequired = errors.New("S3 credentials are required")

// runDeploymentControl wires the self-hosted deployment runtime. Runtime state
// is local by default and shared through JetStream in the opt-in HA profile.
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

	// Single config-typed read of the deployment secret: both the receipt
	// lifecycle and the REST request API share the one value (only-secret).
	authToken := config.AuthToken()
	if authToken == "" {
		slog.Warn("STRAW_AUTH_TOKEN is empty: the request API is running WITHOUT authentication; set STRAW_AUTH_TOKEN to enable it")
	}

	requestHandler, proxyHandler, err := newControlHandlers(cfg, natsConn, configCache, registry, sticky, inflight, metrics, receipts, authToken)
	if err != nil {
		return fmt.Errorf("setup control handlers: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/requests", requestHandler)

	err = registerReceiptHandlers(mux, receipts, authToken)
	if err != nil {
		return err
	}

	err = setupConfiguredRuntimeAdmin(ctx, cfg, natsConn, configCache, registry, inflight, mux)
	if err != nil {
		return err
	}

	return serveDeployment(ctx, cfg, proxyHandler.Wrap(mux), metricsRegistry, runtimeReadiness(state))
}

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

func setupReceiptTransport(ctx context.Context, cfg config.ControlConfig) (*receipt.Service, error) {
	storageCfg := cfg.ObjectStorage
	if !storageCfg.Enabled {
		return nil, nil
	}

	signingKey := []byte(os.Getenv(storageCfg.SigningKeyEnv))

	var store objectstore.Store
	if storageCfg.Backend == "local" {
		store = objectstore.Local{Root: storageCfg.LocalDirectory}
	} else {
		accessKey, secretKey := os.Getenv(storageCfg.AccessKeyEnv), os.Getenv(storageCfg.SecretKeyEnv)
		if accessKey == "" || secretKey == "" {
			return nil, fmt.Errorf("setup object storage: %w", errS3CredentialsRequired)
		}

		store = objectstore.S3{Endpoint: storageCfg.Endpoint, Bucket: storageCfg.Bucket, Region: storageCfg.Region, AccessKey: accessKey, SecretKey: secretKey, SessionToken: os.Getenv(storageCfg.SessionTokenEnv), ServerSideEncryption: storageCfg.ServerSideEncryption, KMSKeyID: storageCfg.KMSKeyID}
	}

	service, err := receipt.New(store, receipt.Config{DownloadBaseURL: storageCfg.DownloadBaseURL, SigningKey: signingKey, MaxObjectBytes: storageCfg.MaxObjectBytes, MaxPartBytes: storageCfg.MaxPartBytes, Retention: time.Duration(storageCfg.RetentionSeconds) * time.Second, AssignmentTTL: time.Duration(storageCfg.AssignmentTTLSeconds) * time.Second})
	if err != nil {
		return nil, fmt.Errorf("setup receipt transport: %w", err)
	}

	go service.RunCleanup(ctx, time.Duration(storageCfg.CleanupIntervalSeconds)*time.Second)

	return service, nil
}

func setupSharedRuntimeState(ctx context.Context, cfg config.ControlConfig, natsConn *natsx.Connection) (control.RuntimeState, string, error) {
	if cfg.RuntimeState.Backend != "jetstream" {
		return nil, "", nil
	}

	operationTimeout := time.Duration(cfg.RuntimeState.OperationTimeoutMS) * time.Millisecond

	probeCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	state, err := control.NewJetStreamRuntimeState(probeCtx, natsConn.Conn, cfg.RuntimeState.Bucket, cfg.RuntimeState.Prefix)
	if err != nil {
		return nil, "", fmt.Errorf("setup shared runtime state: %w", err)
	}

	instanceID := os.Getenv(cfg.RuntimeState.InstanceIDEnv)
	if instanceID == "" {
		instanceID, err = control.NewRuntimeInstanceID()
		if err != nil {
			return nil, "", fmt.Errorf("generate Control instance id: %w", err)
		}
	}

	err = sdkegress.ValidateSubjectToken(instanceID)
	if err != nil {
		return nil, "", fmt.Errorf("invalid Control instance id: %w", err)
	}

	go control.RunInstanceLease(ctx, state, instanceID, time.Duration(cfg.RuntimeState.InstanceTTLMS)*time.Millisecond)

	return state, instanceID, nil
}

func setupRuntimeAdmin(ctx context.Context, cfg config.ControlConfig, natsConn *natsx.Connection, configCache *control.ConfigCache, registry *control.WorkerRegistry, inflight *control.InFlightRegistry, mux *http.ServeMux) error {
	store, err := control.NewNATSConfigStore(natsConn.Conn, cfg.RuntimeAdmin.Bucket, cfg.RuntimeAdmin.HistoryLimit, configCache.Snapshot())
	if err != nil {
		return fmt.Errorf("setup runtime configuration: %w", err)
	}

	adminAuth, err := control.NewAdminAuthenticator(os.Getenv(cfg.RuntimeAdmin.TokenEnv))
	if err != nil {
		return fmt.Errorf("setup runtime administration authorization: %w", err)
	}

	admin, err := control.NewAdminService(store, configCache, registry, inflight, natsConn)
	if err != nil {
		return fmt.Errorf("setup runtime administration: %w", err)
	}

	err = admin.SetupRolloutAcks(natsConn)
	if err != nil {
		return fmt.Errorf("setup runtime rollout status: %w", err)
	}

	err = admin.SetupConfigInvalidation(natsConn)
	if err != nil {
		return fmt.Errorf("setup runtime configuration invalidation: %w", err)
	}

	go admin.RunRepublisher(ctx)

	control.NewAdminHandler(admin, adminAuth).Register(mux)

	return nil
}

func newDeploymentConfigCache() *control.ConfigCache {
	snapshot := config.NewSnapshot(1)
	snapshot.RoutingRules = []config.RoutingRule{{
		ID:           "default",
		Priority:     defaultRoutePriority,
		Enabled:      true,
		TargetPoolID: config.DefaultPoolID,
	}}

	snapshot.ExecutorPools = []config.ExecutorPool{{
		ID:           config.DefaultPoolID,
		ExecutorType: "egress",
		Enabled:      true,
	}}

	for _, name := range fingerprint.Names() {
		snapshot.FingerprintProfiles = append(snapshot.FingerprintProfiles, config.FingerprintProfile{
			Name:              name,
			SupportedByWorker: true,
			Enabled:           true,
			ExecutorType:      "egress",
			ProfileRef:        name,
			ContractRevision:  fingerprint.ContractRevision,
		})
	}

	return control.NewConfigCache(snapshot)
}
