package control

import (
	"context"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

// StaticRuleProvider serves rules from memory in tests.
type StaticRuleProvider struct {
	mu    sync.Mutex
	rules []RoutingRule
}

// NewStaticRuleProvider builds a StaticRuleProvider from a flat rule list.
func NewStaticRuleProvider(rules []RoutingRule) *StaticRuleProvider {
	return &StaticRuleProvider{rules: append([]RoutingRule(nil), rules...)}
}

// Rules returns a copy of the registered rules.
func (p *StaticRuleProvider) Rules() []RoutingRule {
	p.mu.Lock()
	defer p.mu.Unlock()

	out := make([]RoutingRule, len(p.rules))
	copy(out, p.rules)

	return out
}

const (
	routingDeploymentID  = defaultFingerprintProfileName
	routingExecutorType  = errorCategoryEgress
	routingPoolID        = "pool"
	routingHost          = "api.example.com"
	routingRegion        = "ap-southeast-2"
	routingIPType        = "residential"
	routingTag           = "datacenter"
	routingSessionID     = "session-1"
	routingFallbackID    = "fallback"
	routingPreferredID   = "preferred"
	routingHostPoolID    = destinationRuleTypeHost
	routingCountryID     = "country"
	routingRegionTag     = "region:au"
	routingWorkerB       = "worker-b"
	routingSharedRouteID = "shared-route"
	routingSharedPoolID  = "shared-pool"
	disabledPoolID       = "disabled-pool"
)

type testRoutingCandidates map[string][]PoolCandidate

func (c testRoutingCandidates) CandidatesForPool(poolID string) []PoolCandidate {
	return append([]PoolCandidate(nil), c[poolID]...)
}

func (c testRoutingCandidates) RecordFailure(string) {}

func routingCandidate(id string) PoolCandidate {
	return PoolCandidate{
		WorkerID:       id,
		SessionID:      id + "-session",
		AssignSubject:  "assign." + id,
		ExecutorType:   routingExecutorType,
		IngressModes:   []string{IngressTypeREST},
		MaxConcurrency: 4,
		AvailableCap:   4,
	}
}

func testRouter(rules []RoutingRule, candidates testRoutingCandidates) *Router {
	policies := make([]PoolPolicy, 0)
	for _, rule := range rules {
		policies = append(policies, PoolPolicy{PoolID: rule.TargetPoolID, Enabled: true})
	}

	return NewRouter(
		NewStaticRuleProvider(rules),
		NewStaticPoolPolicyProvider(policies),
		candidates,
		NewStickyStore(nil),
		nil,
		nil,
	)
}

func TestRouterRulePriority(t *testing.T) {
	router := testRouter([]RoutingRule{
		{ID: routingFallbackID, Priority: 20, Enabled: true, TargetPoolID: routingFallbackID},
		{ID: routingPreferredID, Priority: 10, Enabled: true, TargetPoolID: routingPreferredID},
	}, testRoutingCandidates{
		routingFallbackID:  {routingCandidate("fallback-worker")},
		routingPreferredID: {routingCandidate("preferred-worker")},
	})

	outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST, TargetHost: "example.com"})
	if !outcome.OK || outcome.RuleID != routingPreferredID || outcome.WorkerID != "preferred-worker" {
		t.Fatalf("route outcome = %+v, want preferred rule and worker", outcome)
	}
}

func TestRouterPreservesInputOrderForEqualPriorityRules(t *testing.T) {
	firstRuleID := "first"
	secondRuleID := "second"
	router := testRouter([]RoutingRule{
		{ID: firstRuleID, Priority: 10, Enabled: true, TargetPoolID: firstRuleID},
		{ID: secondRuleID, Priority: 10, Enabled: true, TargetPoolID: secondRuleID},
	}, testRoutingCandidates{
		firstRuleID:  {routingCandidate("first-worker")},
		secondRuleID: {routingCandidate("second-worker")},
	})

	if outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST}); !outcome.OK || outcome.RuleID != firstRuleID {
		t.Fatalf("equal-priority outcome = %+v, want first rule %q", outcome, firstRuleID)
	}
}

func TestRouterOrdersTiedWorkersByID(t *testing.T) {
	router := testRouter([]RoutingRule{
		{ID: "tie-rule", Priority: 1, Enabled: true, TargetPoolID: routingPoolID},
	}, testRoutingCandidates{routingPoolID: {
		routingCandidate("worker-c"),
		routingCandidate("worker-a"),
		routingCandidate("worker-b"),
	}})

	for i, want := range []string{proxyTestWorkerA, routingWorkerB, "worker-c"} {
		outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
		if !outcome.OK || outcome.WorkerID != want {
			t.Fatalf("selection %d = %+v, want worker %q", i, outcome, want)
		}
	}
}

func TestRouterHostAndIngressMatching(t *testing.T) {
	rules := []RoutingRule{
		{ID: routingHostPoolID, Priority: 1, Enabled: true, TargetPoolID: routingHostPoolID, Match: MatchConditions{TargetHost: routingHost, IngressType: IngressTypeREST}},
	}
	router := testRouter(rules, testRoutingCandidates{routingHostPoolID: {routingCandidate("host-worker")}})

	if got := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST, TargetHost: "other.example.com"}); got.ErrorCode != RouteNoMatch {
		t.Fatalf("wrong host outcome = %+v, want %s", got, ErrorRegistry[RouteNoMatch].Code)
	}
	if got := router.Evaluate(context.Background(), RouteRequest{TargetHost: routingHost}); got.ErrorCode != RouteNoMatch {
		t.Fatalf("omitted ingress outcome = %+v, want %s", got, ErrorRegistry[RouteNoMatch].Code)
	}
	if got := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST, TargetHost: routingHost}); !got.OK || got.WorkerID != "host-worker" {
		t.Fatalf("matching host/ingress outcome = %+v", got)
	}
}

func TestRouterEquivalentAcrossRESTProxyAndConnectIngresses(t *testing.T) {
	t.Parallel()
	rule := RoutingRule{
		ID: routingSharedRouteID, Priority: 1, Enabled: true, TargetPoolID: routingPoolID,
		Match: MatchConditions{Country: "AU", Region: routingRegion, IPType: routingIPType},
	}
	candidate := routingCandidate("shared-worker")
	candidate.Countries = []string{"AU"}
	candidate.Regions = []string{routingRegion}
	candidate.IPTypes = []string{routingIPType}
	candidate.IngressModes = []string{IngressTypeREST, IngressTypeHTTPProxy, IngressTypeConnect}
	router := testRouter([]RoutingRule{rule}, testRoutingCandidates{routingPoolID: {candidate}})

	var first RouteOutcome
	for i, ingress := range []string{IngressTypeREST, IngressTypeHTTPProxy, IngressTypeConnect} {
		outcome := router.Evaluate(context.Background(), RouteRequest{
			Country: "AU", Region: routingRegion, IPType: routingIPType,
			IngressType: ingress, TargetHost: routingHost,
		})
		if i == 0 {
			first = outcome
		}
		if !outcome.OK || outcome.RuleID != first.RuleID || outcome.PoolID != first.PoolID || outcome.WorkerID != first.WorkerID {
			t.Fatalf("%s outcome = %+v, want same decision as REST %+v", ingress, outcome, first)
		}
	}
}

func TestRouterTagsCountryRegionAndIPTypeFilterWorkers(t *testing.T) {
	matching := routingCandidate("matching")
	matching.Tags = []string{routingTag, "blue"}
	matching.Countries = []string{"AU"}
	matching.Regions = []string{routingRegion}
	matching.IPTypes = []string{routingIPType}

	wrong := routingCandidate("wrong")
	wrong.Tags = []string{routingTag}
	wrong.Countries = []string{"US"}
	wrong.Regions = []string{"us-west-1"}
	wrong.IPTypes = []string{routingTag}

	rule := RoutingRule{
		ID: "constrained", Priority: 1, Enabled: true, TargetPoolID: routingPoolID,
		Match: MatchConditions{Tags: []string{routingTag}, Country: "AU", Region: routingRegion, IPType: routingIPType},
	}
	router := testRouter([]RoutingRule{rule}, testRoutingCandidates{routingPoolID: {wrong, matching}})

	outcome := router.Evaluate(context.Background(), RouteRequest{
		Tags: []string{routingTag}, Country: "AU", Region: routingRegion, IPType: routingIPType, IngressType: IngressTypeREST,
	})
	if !outcome.OK || outcome.WorkerID != "matching" {
		t.Fatalf("constrained outcome = %+v, want matching worker", outcome)
	}
}

func TestRouterMissingWorkerCapabilityIsNotWildcard(t *testing.T) {
	candidate := routingCandidate("missing-country")
	candidate.Countries = nil
	rule := RoutingRule{ID: routingCountryID, Priority: 1, Enabled: true, TargetPoolID: routingPoolID}
	router := testRouter([]RoutingRule{rule}, testRoutingCandidates{routingPoolID: {candidate}})

	outcome := router.Evaluate(context.Background(), RouteRequest{Country: "AU", IngressType: IngressTypeREST})
	if outcome.ErrorCode != RouteUnavailable {
		t.Fatalf("missing capability outcome = %+v, want %s", outcome, ErrorRegistry[RouteUnavailable].Code)
	}
}

func TestRouterCapacity(t *testing.T) {
	candidate := routingCandidate("full")
	candidate.ActiveRequests = candidate.MaxConcurrency
	candidate.AvailableCap = 0
	rule := RoutingRule{ID: "capacity", Priority: 1, Enabled: true, TargetPoolID: routingPoolID}
	router := testRouter([]RoutingRule{rule}, testRoutingCandidates{routingPoolID: {candidate}})

	outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if outcome.ErrorCode != ExecutorCapacityExhausted {
		t.Fatalf("capacity outcome = %+v, want %s", outcome, ErrorRegistry[ExecutorCapacityExhausted].Code)
	}
}

func TestRouterStickySelection(t *testing.T) {
	sticky := NewStickyStore(nil)
	err := sticky.Set(context.Background(), routingSessionID, routingWorkerB, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rule := RoutingRule{ID: "sticky", Priority: 1, Enabled: true, TargetPoolID: routingPoolID, StickySessionTTLSeconds: 60}
	router := NewRouter(
		NewStaticRuleProvider([]RoutingRule{rule}),
		NewStaticPoolPolicyProvider([]PoolPolicy{{PoolID: routingPoolID, Enabled: true}}),
		testRoutingCandidates{routingPoolID: {routingCandidate("worker-a"), routingCandidate(routingWorkerB)}},
		sticky,
		nil,
		nil,
	)

	outcome := router.Evaluate(context.Background(), RouteRequest{StickySessionID: routingSessionID, IngressType: IngressTypeREST})
	if !outcome.OK || !outcome.Sticky || outcome.WorkerID != routingWorkerB {
		t.Fatalf("sticky outcome = %+v, want %s sticky selection", outcome, routingWorkerB)
	}
}

func TestRouterStickyFallback(t *testing.T) {
	sticky := NewStickyStore(nil)
	err := sticky.Set(context.Background(), routingSessionID, "gone", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rule := RoutingRule{ID: "fallback", Priority: 1, Enabled: true, TargetPoolID: routingPoolID, StickySessionTTLSeconds: 60, AllowStickyFallback: true}
	router := NewRouter(
		NewStaticRuleProvider([]RoutingRule{rule}),
		NewStaticPoolPolicyProvider([]PoolPolicy{{PoolID: routingPoolID, Enabled: true}}),
		testRoutingCandidates{routingPoolID: {routingCandidate("available")}},
		sticky,
		nil,
		nil,
	)

	outcome := router.Evaluate(context.Background(), RouteRequest{StickySessionID: routingSessionID, IngressType: IngressTypeREST})
	if !outcome.OK || outcome.WorkerID != "available" || !outcome.Sticky {
		t.Fatalf("sticky fallback outcome = %+v", outcome)
	}
	worker, ok, err := sticky.Get(context.Background(), routingSessionID)
	if err != nil || !ok || worker != "available" {
		t.Fatalf("sticky pin = %q, %v, %v; want available", worker, ok, err)
	}
}

func TestStickyStoreDeletesExpiredEntryOnGet(t *testing.T) {
	now := time.Unix(0, 0)
	store := NewStickyStore(func() time.Time { return now })
	err := store.Set(context.Background(), routingSessionID, routingWorkerB, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(time.Minute + time.Nanosecond)
	worker, ok, err := store.Get(context.Background(), routingSessionID)
	if err != nil || ok {
		t.Fatalf("expired sticky worker = %q, %v, %v; want a miss", worker, ok, err)
	}
	if got := len(store.entries); got != 0 {
		t.Fatalf("retained expired entries = %d, want 0", got)
	}
}

func TestStickyStoreSweepsExpiredEntries(t *testing.T) {
	now := time.Unix(0, 0)
	store := NewStickyStore(func() time.Time { return now })
	for i := range 10_000 {
		err := store.Set(context.Background(), "session-"+strconv.Itoa(i), routingWorkerB, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
	}

	now = now.Add(2 * time.Minute)
	err := store.Set(context.Background(), "active-session", routingWorkerB, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	if got := len(store.entries); got != 1 {
		t.Fatalf("retained sticky entries = %d, want only the active session", got)
	}
	worker, ok, err := store.Get(context.Background(), "active-session")
	if err != nil || !ok || worker != routingWorkerB {
		t.Fatalf("active sticky worker = %q, %v, %v; want %q, true", worker, ok, err, routingWorkerB)
	}
}

func TestRouterOmittedHintsUseUnconstrainedRule(t *testing.T) {
	rules := []RoutingRule{
		{ID: "country-only", Priority: 1, Enabled: true, TargetPoolID: "country", Match: MatchConditions{Country: "AU"}},
		{ID: routingDeploymentID, Priority: 10, Enabled: true, TargetPoolID: routingDeploymentID},
	}
	router := testRouter(rules, testRoutingCandidates{
		"country":           {{WorkerID: "country-worker", ExecutorType: routingExecutorType, AvailableCap: 1, IngressModes: []string{IngressTypeREST}}},
		routingDeploymentID: {{WorkerID: "default-worker", ExecutorType: routingExecutorType, AvailableCap: 1, IngressModes: []string{IngressTypeREST}}},
	})

	outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if !outcome.OK || outcome.RuleID != routingDeploymentID || outcome.WorkerID != "default-worker" {
		t.Fatalf("omitted hints outcome = %+v, want unconstrained default rule", outcome)
	}
}

func TestRouterEnforcesPoolEnabledTypeTagsAndCapabilities(t *testing.T) {
	t.Parallel()

	wrongType := routingCandidate("wrong-type")
	wrongType.Tags = []string{routingRegionTag, routingIPType}
	wrongType.Countries = []string{"AU"}
	wrongType.Regions = []string{routingRegion}
	wrongType.IPTypes = []string{routingIPType}
	wrongType.ExecutorType = "wrong"
	missingTag := routingCandidate("missing-tag")
	missingTag.Tags = []string{routingRegionTag}
	missingTag.Countries = []string{"AU"}
	missingTag.Regions = []string{routingRegion}
	missingTag.IPTypes = []string{routingIPType}
	wrongCapability := routingCandidate("wrong-capability")
	wrongCapability.Tags = []string{routingRegionTag, routingIPType}
	wrongCapability.Countries = []string{"US"}
	wrongCapability.Regions = []string{"us-west-1"}
	wrongCapability.IPTypes = []string{routingIPType}
	matching := routingCandidate("matching")
	matching.Tags = []string{routingRegionTag, routingIPType}
	matching.Countries = []string{"AU"}
	matching.Regions = []string{routingRegion}
	matching.IPTypes = []string{routingIPType}

	rule := RoutingRule{ID: "restricted", Enabled: true, TargetPoolID: routingPoolID}
	policy := PoolPolicy{
		PoolID: routingPoolID, Enabled: true, ExecutorType: routingExecutorType,
		Tags: []string{routingIPType}, AllowedCountries: []string{"AU"}, AllowedRegions: []string{routingRegion}, AllowedIPTypes: []string{routingIPType},
	}
	degraded := matching
	degraded.WorkerID = "degraded"
	degraded.Degraded = true
	allowDegraded := policy
	allowDegraded.AllowDegradedWorkers = true
	disabled := policy
	disabled.Enabled = false

	tests := []struct {
		name       string
		policy     PoolPolicy
		candidates testRoutingCandidates
		request    RouteRequest
		wantWorker string
		wantError  ErrorCode
	}{
		{
			name:       "filters type tags and capabilities",
			policy:     policy,
			candidates: testRoutingCandidates{routingPoolID: {wrongType, missingTag, wrongCapability, matching}},
			request:    RouteRequest{IngressType: IngressTypeREST, Country: "AU", Region: routingRegion, IPType: routingIPType},
			wantWorker: "matching",
		},
		{
			name:       "rejects degraded workers by default",
			policy:     policy,
			candidates: testRoutingCandidates{routingPoolID: {degraded}},
			request:    RouteRequest{IngressType: IngressTypeREST},
			wantError:  RouteUnavailable,
		},
		{
			name:       "allows degraded workers when enabled",
			policy:     allowDegraded,
			candidates: testRoutingCandidates{routingPoolID: {degraded}},
			request:    RouteRequest{IngressType: IngressTypeREST},
			wantWorker: "degraded",
		},
		{
			name:       "rejects disabled pools",
			policy:     disabled,
			candidates: testRoutingCandidates{routingPoolID: {matching}},
			request:    RouteRequest{IngressType: IngressTypeREST},
			wantError:  RouteUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(NewStaticRuleProvider([]RoutingRule{rule}), NewStaticPoolPolicyProvider([]PoolPolicy{tt.policy}), tt.candidates, NewStickyStore(nil), nil, nil)
			outcome := router.Evaluate(context.Background(), tt.request)
			if tt.wantError != 0 {
				if outcome.ErrorCode != tt.wantError {
					t.Fatalf("outcome = %+v, want error %s", outcome, ErrorRegistry[tt.wantError].Code)
				}

				return
			}
			if !outcome.OK || outcome.WorkerID != tt.wantWorker {
				t.Fatalf("outcome = %+v, want worker %s", outcome, tt.wantWorker)
			}
		})
	}
}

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

func TestPoolPoliciesFromSnapshotIncludesUpstreamProxy(t *testing.T) {
	t.Parallel()

	const proxyID = "proxy-profile"
	policies := poolPoliciesFromSnapshot([]config.ExecutorPool{
		{ID: "direct", Enabled: true},
		{ID: "proxy", Enabled: true, UpstreamProxy: &config.ExecutorPoolUpstreamProxy{ID: proxyID, TrustedRemoteResolution: true}},
	})
	if len(policies) != 2 {
		t.Fatalf("policies = %+v", policies)
	}
	if policies[0].UpstreamProxyID != "" || policies[0].TrustedRemoteResolution {
		t.Fatalf("direct policy = %+v", policies[0])
	}
	if policies[1].UpstreamProxyID != proxyID || !policies[1].TrustedRemoteResolution {
		t.Fatalf("proxy policy = %+v", policies[1])
	}
}

func TestDeriveProviderSessionID(t *testing.T) {
	t.Parallel()

	route := RouteOutcome{PoolID: "pool-au", UpstreamProxyID: "brightdata-resi", StickySessionTTLSeconds: 900}
	const want = "58edf87becfa6418564dfcb17fe1d7d7"
	got := deriveProviderSessionID(route, "AU", testProxyRegion, routingIPType, testStickySessionID)
	if got != want {
		t.Fatalf("provider session ID = %q, want %q", got, want)
	}

	changedRoutes := []RouteOutcome{
		{PoolID: "pool-nz", UpstreamProxyID: route.UpstreamProxyID, StickySessionTTLSeconds: route.StickySessionTTLSeconds},
		{PoolID: route.PoolID, UpstreamProxyID: "other-proxy", StickySessionTTLSeconds: route.StickySessionTTLSeconds},
	}
	for _, changed := range changedRoutes {
		if changedID := deriveProviderSessionID(changed, "AU", testProxyRegion, routingIPType, testStickySessionID); changedID == got {
			t.Errorf("changed route produced unchanged provider session ID: %+v", changed)
		}
	}
	for _, inputs := range [][4]string{
		{"NZ", testProxyRegion, routingIPType, testStickySessionID},
		{"AU", "vic", routingIPType, testStickySessionID},
		{"AU", testProxyRegion, "datacenter", testStickySessionID},
		{"AU", testProxyRegion, routingIPType, "checkout-43"},
	} {
		if changedID := deriveProviderSessionID(route, inputs[0], inputs[1], inputs[2], inputs[3]); changedID == got {
			t.Errorf("changed inputs %q produced unchanged provider session ID", inputs)
		}
	}

	withoutProxy := route
	withoutProxy.UpstreamProxyID = ""
	withoutTTL := route
	withoutTTL.StickySessionTTLSeconds = 0
	for name, value := range map[string]string{
		"empty sticky ID": deriveProviderSessionID(route, "AU", testProxyRegion, routingIPType, ""),
		"zero TTL":        deriveProviderSessionID(withoutTTL, "AU", testProxyRegion, routingIPType, testStickySessionID),
		"empty proxy ID":  deriveProviderSessionID(withoutProxy, "AU", testProxyRegion, routingIPType, testStickySessionID),
	} {
		if value != "" {
			t.Errorf("%s provider session ID = %q, want empty", name, value)
		}
	}
}

func TestRouterRoundRobinTieBreakerIsSharedAcrossRequests(t *testing.T) {
	t.Parallel()

	const (
		workerA = "worker-a"
		workerB = "worker-b"
	)
	rule := RoutingRule{ID: "rr-route", Enabled: true, TargetPoolID: routingPoolID}
	policy := PoolPolicy{PoolID: routingPoolID, Enabled: true}
	candidates := testRoutingCandidates{routingPoolID: {routingCandidate(workerA), routingCandidate(workerB)}}
	router := NewRouter(NewStaticRuleProvider([]RoutingRule{rule}), NewStaticPoolPolicyProvider([]PoolPolicy{policy}), candidates, NewStickyStore(nil), nil, nil)

	first := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	second := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	third := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if !first.OK || !second.OK || !third.OK {
		t.Fatalf("round-robin outcomes = %+v, %+v, %+v", first, second, third)
	}
	if first.WorkerID == second.WorkerID {
		t.Fatalf("first two requests selected the same worker %q", first.WorkerID)
	}
	if third.WorkerID != first.WorkerID {
		t.Fatalf("third request worker = %q, want rotation back to %q", third.WorkerID, first.WorkerID)
	}
}
