package main

import (
	"context"
	"runtime/debug"
	"sync/atomic"
	"testing"
	"time"

	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	internalegress "git.kwilabs.net/straw/straw-monorepo/server/internal/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

func TestBuildCapabilitiesUsesDeploymentPool(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultEgress()
	caps := buildCapabilities(cfg)
	if len(caps.AllowedPools) != 1 || caps.AllowedPools[0].GetDeploymentId() != config.DefaultDeploymentID || caps.AllowedPools[0].GetPoolId() != config.DefaultPoolID {
		t.Fatalf("AllowedPools = %+v, want deployment default", caps.AllowedPools)
	}
	if caps.MaxConcurrency != cfg.Capabilities.MaxConcurrency || caps.MaxConcurrency != 4 {
		t.Fatalf("MaxConcurrency = %d, config default = %d, want 4", caps.MaxConcurrency, cfg.Capabilities.MaxConcurrency)
	}
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("build info unavailable")
	}
	if caps.SoftwareVersion != buildInfo.Main.Version {
		t.Fatalf("SoftwareVersion = %q, want %q", caps.SoftwareVersion, buildInfo.Main.Version)
	}
}

func TestBuildCapabilitiesUsesConfiguredPools(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultEgress()
	cfg.Capabilities.AllowedPools = []config.EgressPoolRef{
		{DeploymentID: config.DefaultDeploymentID, PoolID: "residential", UpstreamProxyID: "provider-resi"},
		{DeploymentID: config.DefaultDeploymentID, PoolID: "datacenter"},
	}
	caps := buildCapabilities(cfg)
	if len(caps.AllowedPools) != 2 || caps.AllowedPools[0].GetDeploymentId() != config.DefaultDeploymentID || caps.AllowedPools[1].GetPoolId() != "datacenter" {
		t.Fatalf("AllowedPools = %+v", caps.AllowedPools)
	}
	if got := caps.AllowedPools[0].GetUpstreamProxyId(); got != "provider-resi" {
		t.Fatalf("upstream proxy id = %q, want provider-resi", got)
	}
}

func TestRunWorkerUsesSDKRuntime(t *testing.T) {
	original := runSDKWorker
	t.Cleanup(func() { runSDKWorker = original })

	called := false
	runSDKWorker = func(_ context.Context, _ *natsx.Connection, id sdkegress.Identity, caps sdkegress.Capabilities, executor *internalegress.Executor, heartbeat time.Duration, _ *atomic.Bool, sessions *internalegress.SessionTracker) error {
		called = true
		if sessions == nil {
			t.Fatal("session tracker = nil, want the collector source")
		}
		if id.WorkerID != "worker-sdk" || id.ExecutorType != "egress" {
			t.Fatalf("identity = %+v", id)
		}
		if executor == nil || heartbeat != 250*time.Millisecond {
			t.Fatalf("executor/heartbeat = %v/%s", executor, heartbeat)
		}
		if len(caps.AllowedPools) != 1 || caps.AllowedPools[0].GetPoolId() != "residential-au" {
			t.Fatalf("allowed pools = %+v", caps.AllowedPools)
		}

		return nil
	}

	cfg := config.DefaultEgress()
	cfg.WorkerID = "worker-sdk"
	cfg.HeartbeatIntervalMs = 250
	cfg.Capabilities.AllowedPools = []config.EgressPoolRef{{DeploymentID: config.DefaultDeploymentID, PoolID: "residential-au"}}
	err := runWorker(context.Background(), nil, cfg, map[string]upstreamproxy.Profile{})
	if err != nil || !called {
		t.Fatalf("runWorker() = %v, called=%v", err, called)
	}
}
