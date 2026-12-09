package control

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

const sharedTestWorkerID = "worker-1"

func TestSharedRegistriesRouteSameWorkerFleet(t *testing.T) {
	t.Parallel()
	state := newFakeRuntimeState()
	a := NewSharedWorkerRegistry(context.Background(), DefaultWorkerTimings(), nil, state, 30*time.Second)
	b := NewSharedWorkerRegistry(context.Background(), DefaultWorkerTimings(), nil, state, 30*time.Second)
	out, err := a.Register(context.Background(), &strawpb.RegisterRequest{WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 2})
	if err != nil || !out.OK {
		t.Fatalf("Register() = %+v, %v", out, err)
	}
	ok, err := b.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{WorkerId: sharedTestWorkerID, SessionId: out.SessionID, Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, MaxConcurrency: 2, AvailableCapacity: 2})
	if err != nil || !ok {
		t.Fatalf("Heartbeat() = %v, %v", ok, err)
	}
	for name, registry := range map[string]*WorkerRegistry{"registering Control": a, "heartbeat Control": b} {
		candidates := registry.CandidatesForPool("default")
		if len(candidates) != 1 || candidates[0].WorkerID != sharedTestWorkerID || candidates[0].SessionID != out.SessionID {
			t.Fatalf("%s candidates = %+v", name, candidates)
		}
	}
}

func TestSharedRegistryFencesReplacedWorkerSession(t *testing.T) {
	t.Parallel()
	state := newFakeRuntimeState()
	a := NewSharedWorkerRegistry(context.Background(), DefaultWorkerTimings(), nil, state, 30*time.Second)
	b := NewSharedWorkerRegistry(context.Background(), DefaultWorkerTimings(), nil, state, 30*time.Second)
	first, _ := a.Register(context.Background(), &strawpb.RegisterRequest{WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS})
	second, _ := b.Register(context.Background(), &strawpb.RegisterRequest{WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS})
	if first.SessionID == second.SessionID {
		t.Fatal("replacement reused fencing session")
	}
	ok, err := a.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{WorkerId: sharedTestWorkerID, SessionId: first.SessionID})
	if err != nil || ok {
		t.Fatalf("stale Heartbeat() = %v, %v", ok, err)
	}
}

func TestSharedHeartbeatRetainsProtocolAndProxyClaim(t *testing.T) {
	t.Parallel()

	const (
		poolID  = "proxy-pool"
		proxyID = "proxy-profile"
	)

	state := newFakeRuntimeState()
	registry := NewSharedWorkerRegistry(context.Background(), DefaultWorkerTimings(), nil, state, 30*time.Second)
	snapshot := config.NewSnapshot(1)
	snapshot.ExecutorPools = []config.ExecutorPool{{
		ID: poolID, ExecutorType: errorCategoryEgress, Enabled: true,
		UpstreamProxy: &config.ExecutorPoolUpstreamProxy{ID: proxyID, TrustedRemoteResolution: true},
	}}
	registry.ApplySnapshot(snapshot)

	outcome, err := registry.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS,
		MaxConcurrency: 2,
		AllowedPools:   []*strawpb.RegisterRequest_PoolRef{{PoolId: poolID, UpstreamProxyId: proxyID}},
	})
	if err != nil || !outcome.OK {
		t.Fatalf("Register() = %+v, %v", outcome, err)
	}

	ok, err := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
		WorkerId: sharedTestWorkerID, SessionId: outcome.SessionID,
		Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, MaxConcurrency: 2, AvailableCapacity: 2,
	})
	if err != nil || !ok {
		t.Fatalf("Heartbeat() = %v, %v", ok, err)
	}

	stored := state.sessions[sharedTestWorkerID]
	if stored.SupportedProtocolMinor != 2 || stored.ProtocolMinor != 2 || len(stored.Pools) != 1 || stored.Pools[0].UpstreamProxyID != proxyID {
		t.Fatalf("shared heartbeat row = %+v", stored)
	}
	candidates := registry.CandidatesForPool(poolID)
	if len(candidates) != 1 || candidates[0].SupportedProtocolMinor != 2 || candidates[0].ProtocolMinor != 2 || candidates[0].UpstreamProxyID != proxyID {
		t.Fatalf("shared candidates = %+v", candidates)
	}
}

func TestOldSharedWorkerRowIsDirectEligibleAndProxyIneligible(t *testing.T) {
	t.Parallel()

	const (
		directPoolID = "direct-pool"
		proxyPoolID  = "proxy-pool"
		proxyID      = "proxy-profile"
	)

	now := time.Now()
	legacy := workerSession{
		SessionID: "legacy-session", ExecutorType: errorCategoryEgress,
		Pools:        []AllowedPool{{PoolID: directPoolID}, {PoolID: proxyPoolID}},
		IngressModes: []string{IngressTypeREST}, MaxConcurrency: 1, AvailableCapacity: 1,
		Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, RegisteredAt: now, LastHeartbeat: now, HasHeartbeat: true,
	}
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal legacy row: %v", err)
	}
	if bytes.Contains(raw, []byte("protocol_minor")) || bytes.Contains(raw, []byte("upstream_proxy_id")) {
		t.Fatalf("zero-value compatibility fields were serialized: %s", raw)
	}

	var decoded workerSession
	err = json.Unmarshal(raw, &decoded)
	if err != nil {
		t.Fatalf("unmarshal legacy row: %v", err)
	}
	state := newFakeRuntimeState()
	state.sessions[sharedTestWorkerID] = decoded
	registry := NewSharedWorkerRegistry(context.Background(), DefaultWorkerTimings(), func() time.Time { return now }, state, 30*time.Second)
	rule := func(poolID string) *StaticRuleProvider {
		return NewStaticRuleProvider([]RoutingRule{{ID: poolID, Enabled: true, TargetPoolID: poolID}})
	}

	direct := NewRouter(
		rule(directPoolID),
		NewStaticPoolPolicyProvider([]PoolPolicy{{PoolID: directPoolID, Enabled: true}}),
		registry, NewStickyStore(nil), nil, nil,
	).Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if !direct.OK || direct.WorkerID != sharedTestWorkerID || direct.ProtocolMinor != 0 {
		t.Fatalf("legacy direct route = %+v", direct)
	}

	proxy := NewRouter(
		rule(proxyPoolID),
		NewStaticPoolPolicyProvider([]PoolPolicy{{PoolID: proxyPoolID, Enabled: true, UpstreamProxyID: proxyID, TrustedRemoteResolution: true}}),
		registry, NewStickyStore(nil), nil, nil,
	).Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if proxy.ErrorCode != RouteUnavailable {
		t.Fatalf("legacy proxy route = %+v, want %s", proxy, ErrorRegistry[RouteUnavailable].Code)
	}
}

func TestSharedInFlightRoutesCancellationToOwningControl(t *testing.T) {
	t.Parallel()
	state := newFakeRuntimeState()
	owner := NewSharedInFlightRegistry(state, "control-a", time.Minute, nil)
	publisher := &recordingPublisher{}
	peer := NewSharedInFlightRegistry(state, "control-b", time.Minute, publisher)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	owner.Register(ctx, "req-1", cancel)

	if !peer.Cancel(context.Background(), "req-1") {
		t.Fatal("peer did not route cancellation")
	}
	if publisher.subject != remoteCancelSubject("control-a") || string(publisher.data) != "req-1" {
		t.Fatalf("published cancellation = %q %q", publisher.subject, publisher.data)
	}
}

func TestSharedStickyBackendPinsAcrossControls(t *testing.T) {
	t.Parallel()
	state := newFakeRuntimeState()
	backendA := NewSharedStickyBackend(state)
	backendB := NewSharedStickyBackend(state)
	rules := []RoutingRule{{ID: "sticky-route", Priority: 1, Enabled: true, TargetPoolID: routingPoolID, StickySessionTTLSeconds: 60}}
	candidates := testRoutingCandidates{routingPoolID: {routingCandidate("worker-a"), routingCandidate("worker-b")}}
	policies := NewStaticPoolPolicyProvider([]PoolPolicy{{PoolID: routingPoolID, Enabled: true}})
	request := RouteRequest{IngressType: IngressTypeREST, StickySessionID: routingSessionID}

	first := NewRouter(NewStaticRuleProvider(rules), policies, candidates, backendA, nil, nil).Evaluate(context.Background(), request)
	second := NewRouter(NewStaticRuleProvider(rules), policies, candidates, backendB, nil, nil).Evaluate(context.Background(), request)
	if !first.OK || !second.OK || !first.Sticky || !second.Sticky || first.WorkerID != second.WorkerID {
		t.Fatalf("shared sticky outcomes = %+v and %+v", first, second)
	}
}
