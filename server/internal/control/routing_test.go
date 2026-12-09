package control

import (
	"context"
	"sync"
	"testing"
)

type StaticRuleProvider struct {
	mu    sync.Mutex
	rules []RoutingRule
}

func NewStaticRuleProvider(rules []RoutingRule) *StaticRuleProvider {
	return &StaticRuleProvider{rules: append([]RoutingRule(nil), rules...)}
}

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
