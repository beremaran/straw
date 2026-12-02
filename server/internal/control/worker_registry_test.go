package control

import (
	"context"
	"strings"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/fingerprint"
)

const localWorkerID = "local-worker"

func TestDeploymentWorkerRegistryRoutesUnprovisionedWorker(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	outcome, err := registry.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: localWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 4,
	})
	if err != nil || !outcome.OK {
		t.Fatalf("Register() = %+v, %v; want success", outcome, err)
	}

	ok, err := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
		WorkerId: localWorkerID, SessionId: outcome.SessionID,
		Health: strawpb.WorkerHealth_WORKER_HEALTH_READY,
	})
	if err != nil || !ok {
		t.Fatalf("Heartbeat() = %v, %v; want success", ok, err)
	}

	candidates := registry.CandidatesForPool("default")
	if len(candidates) != 1 || candidates[0].WorkerID != localWorkerID {
		t.Fatalf("CandidatesForPool() = %+v, want local-worker", candidates)
	}
}

func TestWorkerRegistrationRejectsUnknownTypedCapabilities(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	requests := []*strawpb.RegisterRequest{
		{WorkerId: "unknown-executor", ExecutorType: strawpb.ExecutorType(99)},
		{WorkerId: "unknown-ingress", ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, SupportedIngressModes: []strawpb.IngressMode{strawpb.IngressMode(99)}},
	}
	for _, request := range requests {
		outcome, err := registerWithProtocol(context.Background(), registry, request, ProtocolMajor, sdkegress.ProtocolMinor)
		if err != nil || outcome.OK || outcome.Reason != rejectCapabilityScope {
			t.Errorf("Register(%s) = %+v, %v; want capability rejection", request.GetWorkerId(), outcome, err)
		}
	}
}

func TestWorkerHeartbeatIgnoresUnknownHealthValue(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	request := &strawpb.RegisterRequest{
		WorkerId: localWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 4,
	}
	outcome, err := registry.Register(context.Background(), request)
	if err != nil || !outcome.OK {
		t.Fatalf("Register() = %+v, %v; want success", outcome, err)
	}

	for _, health := range []strawpb.WorkerHealth{
		strawpb.WorkerHealth_WORKER_HEALTH_READY,
		strawpb.WorkerHealth(99),
	} {
		ok, heartbeatErr := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
			WorkerId: localWorkerID, SessionId: outcome.SessionID, Health: health,
		})
		if heartbeatErr != nil || !ok {
			t.Fatalf("Heartbeat(%v) = %v, %v; want success", health, ok, heartbeatErr)
		}
	}

	workers := registry.Workers()
	if len(workers) != 1 || workers[0].State != RuntimeReady {
		t.Fatalf("worker state after unknown health heartbeat = %+v, want one ready worker", workers)
	}
}

func TestWorkerRegistrationAcceptsOnlyExactCatalogueCapabilities(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	request := func(id string, profiles []string) *strawpb.RegisterRequest {
		return &strawpb.RegisterRequest{
			WorkerId: id, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 4, SupportedFingerprintProfiles: profiles,
		}
	}

	outcome, err := registry.Register(context.Background(), request("complete-catalogue", fingerprint.Names()))
	if err != nil || !outcome.OK {
		t.Fatalf("complete catalogue registration = %+v, %v; want success", outcome, err)
	}

	for _, test := range []struct {
		name     string
		profiles []string
	}{
		{name: "unknown", profiles: []string{"firefox_999"}},
		{name: "duplicate", profiles: []string{fingerprintProfileChrome120, fingerprintProfileChrome120}},
	} {
		outcome, err = registry.Register(context.Background(), request(test.name, test.profiles))
		if err != nil || outcome.OK || outcome.Reason != rejectCapabilityScope {
			t.Errorf("%s registration = %+v, %v; want capability rejection", test.name, outcome, err)
		}
	}
}

func TestWorkerRegistrationValidatesConfiguredPoolMembership(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	snapshot := config.NewSnapshot(1)
	snapshot.ExecutorPools = []config.ExecutorPool{
		{ID: config.DefaultPoolID, ExecutorType: errorCategoryEgress, Enabled: true},
		{ID: routingIPType, ExecutorType: errorCategoryEgress, Enabled: true},
	}
	registry.ApplySnapshot(snapshot)

	request := func(refs ...*strawpb.RegisterRequest_PoolRef) *strawpb.RegisterRequest {
		return &strawpb.RegisterRequest{WorkerId: "pool-worker", ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, AllowedPools: refs}
	}

	accepted, err := registry.Register(context.Background(), request(
		&strawpb.RegisterRequest_PoolRef{PoolId: config.DefaultPoolID},
		&strawpb.RegisterRequest_PoolRef{PoolId: routingIPType},
	))
	if err != nil || !accepted.OK {
		t.Fatalf("multi-pool registration = %+v, %v", accepted, err)
	}

	for name, refs := range map[string][]*strawpb.RegisterRequest_PoolRef{
		"unknown":          {{PoolId: "missing"}},
		"duplicate":        {{PoolId: routingIPType}, {PoolId: routingIPType}},
		"wrong deployment": {{DeploymentId: "other", PoolId: routingIPType}},
	} {
		requestCopy := request(refs...)
		requestCopy.WorkerId = "invalid-" + strings.ReplaceAll(name, " ", "-")
		outcome, regErr := registry.Register(context.Background(), requestCopy)
		if regErr != nil || outcome.OK || outcome.Reason != rejectInvalidPool {
			t.Errorf("%s registration = %+v, %v; want %s", name, outcome, regErr, rejectInvalidPool)
		}
	}
}

func TestWorkerRegistrationNegotiatesMinorAndValidatesProxyClaims(t *testing.T) {
	t.Parallel()

	const (
		directPoolID = "direct-pool"
		proxyPoolID  = "proxy-pool"
		proxyID      = "proxy-profile"
	)

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	snapshot := config.NewSnapshot(1)
	snapshot.ExecutorPools = []config.ExecutorPool{
		{ID: directPoolID, ExecutorType: errorCategoryEgress, Enabled: true},
		{ID: proxyPoolID, ExecutorType: errorCategoryEgress, Enabled: true, UpstreamProxy: &config.ExecutorPoolUpstreamProxy{ID: proxyID, TrustedRemoteResolution: true}},
	}
	registry.ApplySnapshot(snapshot)

	tests := []struct {
		name            string
		minor           uint32
		poolID          string
		upstreamProxyID string
		wantOK          bool
		wantReason      string
	}{
		{name: "minor-0-direct", minor: 0, poolID: directPoolID, wantOK: true},
		{name: "minor-1-direct", minor: 1, poolID: directPoolID, wantOK: true},
		{name: "minor-1-proxy", minor: 1, poolID: proxyPoolID, upstreamProxyID: proxyID, wantReason: rejectIncompatibleProto},
		{name: "minor-2-proxy", minor: 2, poolID: proxyPoolID, upstreamProxyID: proxyID, wantOK: true},
		{name: "future-minor", minor: sdkegress.ProtocolMinor + 1, poolID: directPoolID, wantReason: rejectIncompatibleProto},
		{name: "direct-with-proxy-claim", minor: 2, poolID: directPoolID, upstreamProxyID: proxyID, wantReason: rejectInvalidPool},
		{name: "proxy-with-empty-claim", minor: 2, poolID: proxyPoolID, wantReason: rejectInvalidPool},
		{name: "proxy-with-wrong-claim", minor: 2, poolID: proxyPoolID, upstreamProxyID: "stale-profile", wantReason: rejectInvalidPool},
	}

	for i, test := range tests {
		request := &strawpb.RegisterRequest{
			WorkerId: "protocol-worker-" + string(rune('a'+i)), ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 1,
			AllowedPools: []*strawpb.RegisterRequest_PoolRef{{PoolId: test.poolID, UpstreamProxyId: test.upstreamProxyID}},
		}
		outcome, err := registerWithProtocol(context.Background(), registry, request, ProtocolMajor, test.minor)
		if err != nil || outcome.OK != test.wantOK || outcome.Reason != test.wantReason {
			t.Errorf("%s registration = %+v, %v; want ok=%v reason=%q", test.name, outcome, err, test.wantOK, test.wantReason)
		}
		if !test.wantOK {
			continue
		}

		session, exists, sessionErr := registry.store.worker(context.Background(), request.WorkerId)
		if sessionErr != nil || !exists || session.SupportedProtocolMinor != test.minor || session.ProtocolMinor != min(sdkegress.ProtocolMinor, test.minor) {
			t.Errorf("%s session minors = supported %d negotiated %d, exists=%v, err=%v", test.name, session.SupportedProtocolMinor, session.ProtocolMinor, exists, sessionErr)
		}

		ok, heartbeatErr := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
			WorkerId: request.WorkerId, SessionId: outcome.SessionID,
			Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, AvailableCapacity: 1,
		})
		if heartbeatErr != nil || !ok {
			t.Fatalf("%s heartbeat = %v, %v", test.name, ok, heartbeatErr)
		}
		var candidate *PoolCandidate
		for _, current := range registry.CandidatesForPool(test.poolID) {
			if current.WorkerID == request.WorkerId {
				candidate = &current

				break
			}
		}
		if candidate == nil || candidate.UpstreamProxyID != test.upstreamProxyID || candidate.SupportedProtocolMinor != test.minor || candidate.ProtocolMinor != min(sdkegress.ProtocolMinor, test.minor) {
			t.Fatalf("%s candidate = %+v", test.name, candidate)
		}
	}
}
