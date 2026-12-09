package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/control"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/fingerprint"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/objectstore"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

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
