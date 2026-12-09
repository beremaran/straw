package control

import (
	"context"
	"net/url"
	"sync"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestRouterUsesRegisteredMembershipAcrossMultiplePools(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	snapshot := config.NewSnapshot(1)
	snapshot.ExecutorPools = []config.ExecutorPool{
		{ID: config.DefaultPoolID, ExecutorType: errorCategoryEgress, Enabled: true},
		{ID: routingIPType, ExecutorType: errorCategoryEgress, Enabled: true, Tags: []string{routingIPType}},
		{ID: disabledPoolID, ExecutorType: errorCategoryEgress, Enabled: false},
	}
	registry.ApplySnapshot(snapshot)

	register := func(id string, refs ...*strawpb.RegisterRequest_PoolRef) string {
		outcome, err := registry.Register(context.Background(), &strawpb.RegisterRequest{WorkerId: id, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, AllowedPools: refs, Tags: []string{routingIPType}, SupportedIngressModes: []strawpb.IngressMode{strawpb.IngressMode_INGRESS_MODE_REST}})
		if err != nil || !outcome.OK {
			t.Fatalf("register %s = %+v, %v", id, outcome, err)
		}
		ok, err := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{WorkerId: id, SessionId: outcome.SessionID, Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, AvailableCapacity: 1})
		if err != nil || !ok {
			t.Fatalf("heartbeat %s = %v, %v", id, ok, err)
		}

		return id
	}
	register("residential-worker", &strawpb.RegisterRequest_PoolRef{PoolId: routingIPType})
	register("default-worker", &strawpb.RegisterRequest_PoolRef{PoolId: config.DefaultPoolID})

	rules := NewStaticRuleProvider([]RoutingRule{
		{ID: routingIPType, Enabled: true, TargetPoolID: routingIPType},
		{ID: disabledPoolID, Enabled: true, TargetPoolID: disabledPoolID},
	})
	router := NewRouter(rules, NewStaticPoolPolicyProvider(poolPoliciesFromSnapshot(snapshot.ExecutorPools)), registry, NewStickyStore(nil), nil, nil)

	if outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST}); !outcome.OK || outcome.WorkerID != "residential-worker" {
		t.Fatalf("residential route = %+v", outcome)
	}
	disabledRouter := NewRouter(NewStaticRuleProvider([]RoutingRule{{ID: disabledPoolID, Enabled: true, TargetPoolID: disabledPoolID}}), NewStaticPoolPolicyProvider(poolPoliciesFromSnapshot(snapshot.ExecutorPools)), registry, NewStickyStore(nil), nil, nil)
	if outcome := disabledRouter.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST}); outcome.OK {
		t.Fatalf("disabled route unexpectedly selected worker: %+v", outcome)
	}
}

func TestRouterFiltersProxyClaimsBeforeStickyAndCapacitySelection(t *testing.T) {
	t.Parallel()

	const proxyID = "proxy-profile"
	rule := RoutingRule{
		ID: "proxy-route", Enabled: true, TargetPoolID: routingPoolID,
		StickySessionTTLSeconds: 90, AllowStickyFallback: true,
	}
	policy := PoolPolicy{
		PoolID: routingPoolID, Enabled: true,
		UpstreamProxyID: proxyID, TrustedRemoteResolution: true,
	}
	stale := routingCandidate("stale-worker")
	stale.UpstreamProxyID = "stale-profile"
	stale.ProtocolMinor = 2
	old := routingCandidate("old-worker")
	old.UpstreamProxyID = proxyID
	old.ProtocolMinor = 1
	matching := routingCandidate("matching-worker")
	matching.UpstreamProxyID = proxyID
	matching.SupportedProtocolMinor = 2
	matching.ProtocolMinor = 2
	matching.ActiveRequests = 3

	for _, sticky := range []bool{false, true} {
		store := NewStickyStore(nil)
		request := RouteRequest{IngressType: IngressTypeREST}
		if sticky {
			request.StickySessionID = routingSessionID
			err := store.Set(context.Background(), routingSessionID, stale.WorkerID, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
		}
		router := NewRouter(
			NewStaticRuleProvider([]RoutingRule{rule}), NewStaticPoolPolicyProvider([]PoolPolicy{policy}),
			testRoutingCandidates{routingPoolID: {stale, old, matching}}, store, nil, nil,
		)
		outcome := router.Evaluate(context.Background(), request)
		if !outcome.OK || outcome.WorkerID != matching.WorkerID || outcome.Sticky != sticky {
			t.Fatalf("sticky=%v outcome = %+v", sticky, outcome)
		}
		if outcome.UpstreamProxyID != proxyID || !outcome.TrustedRemoteResolution || outcome.StickySessionTTLSeconds != 90 || outcome.ProtocolMinor != 2 {
			t.Fatalf("sticky=%v route metadata = %+v", sticky, outcome)
		}
	}

	stale.AvailableCap = 0
	old.AvailableCap = 0
	withoutMatching := NewRouter(
		NewStaticRuleProvider([]RoutingRule{rule}), NewStaticPoolPolicyProvider([]PoolPolicy{policy}),
		testRoutingCandidates{routingPoolID: {stale, old}}, NewStickyStore(nil), nil, nil,
	).Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if withoutMatching.ErrorCode != RouteUnavailable {
		t.Fatalf("ineligible full candidates outcome = %+v, want %s", withoutMatching, ErrorRegistry[RouteUnavailable].Code)
	}
}

func TestDispatcherRotatesTiedWorkers(t *testing.T) {
	const poolID = "tie-pool"

	snapshot := config.NewSnapshot(1)
	snapshot.ExecutorPools = []config.ExecutorPool{{ID: poolID, ExecutorType: routingExecutorType, Enabled: true}}
	snapshot.RoutingRules = []config.RoutingRule{{ID: "tie-rule", Enabled: true, TargetPoolID: poolID}}
	prepared := prepareCachedSnapshot(snapshot)
	workers := testRoutingCandidates{poolID: {
		routingCandidate("worker-a"),
		routingCandidate("worker-b"),
		routingCandidate("worker-c"),
	}}
	in := DispatchInput{
		Identity: Identity{APIKeyID: deploymentIdentityID, ScopeType: ScopeDeployment},
		Request:  &ValidatedRequest{URL: &url.URL{Scheme: "https", Host: routingHost}, IngressType: IngressTypeREST},
	}
	wantCounts := map[string]int{"worker-a": 10, "worker-b": 10, "worker-c": 10}

	assertCounts := func(t *testing.T, counts map[string]int) {
		t.Helper()

		for workerID, want := range wantCounts {
			if counts[workerID] != want {
				t.Fatalf("worker selection counts = %v, want each of %v to receive %d requests", counts, wantCounts, want)
			}
		}
	}

	t.Run("sequential", func(t *testing.T) {
		dispatcher := testDispatcher(t, RequestDispatcherOptions{Workers: workers, Sticky: NewStickyStore(nil)})
		counts := make(map[string]int)
		for range 30 {
			outcome := dispatcher.route(context.Background(), in, prepared)
			if !outcome.OK {
				t.Fatalf("route outcome = %+v, want OK", outcome)
			}

			counts[outcome.WorkerID]++
		}

		assertCounts(t, counts)
	})

	t.Run("concurrent", func(t *testing.T) {
		dispatcher := testDispatcher(t, RequestDispatcherOptions{Workers: workers, Sticky: NewStickyStore(nil)})
		var (
			mu     sync.Mutex
			counts = make(map[string]int)
			wg     sync.WaitGroup
		)

		for range 3 {
			wg.Go(func() {
				for range 10 {
					outcome := dispatcher.route(context.Background(), in, prepared)
					if !outcome.OK {
						t.Errorf("route outcome = %+v, want OK", outcome)

						return
					}

					mu.Lock()
					counts[outcome.WorkerID]++
					mu.Unlock()
				}
			})
		}

		wg.Wait()
		assertCounts(t, counts)
	})
}
