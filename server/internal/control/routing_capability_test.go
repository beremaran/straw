package control

import (
	"context"
	"testing"

	"github.com/beremaran/straw/server/internal/config"
)

func TestRouterEquivalentAcrossRESTProxyAndConnectIngresses(t *testing.T) {
	t.Parallel()
	rule := config.RoutingRule{
		ID: routingSharedRouteID, Priority: 1, Enabled: true, TargetPoolID: routingPoolID,
		Match: config.MatchConditions{Country: "AU", Region: routingRegion, IPType: routingIPType},
	}
	candidate := routingCandidate("shared-worker")
	candidate.Countries = []string{"AU"}
	candidate.Regions = []string{routingRegion}
	candidate.IPTypes = []string{routingIPType}
	candidate.IngressModes = []string{IngressTypeREST, IngressTypeHTTPProxy, IngressTypeConnect}
	router := testRouter([]config.RoutingRule{rule}, testRoutingCandidates{routingPoolID: {candidate}})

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

	rule := config.RoutingRule{
		ID: "constrained", Priority: 1, Enabled: true, TargetPoolID: routingPoolID,
		Match: config.MatchConditions{Tags: []string{routingTag}, Country: "AU", Region: routingRegion, IPType: routingIPType},
	}
	router := testRouter([]config.RoutingRule{rule}, testRoutingCandidates{routingPoolID: {wrong, matching}})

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
	rule := config.RoutingRule{ID: routingCountryID, Priority: 1, Enabled: true, TargetPoolID: routingPoolID}
	router := testRouter([]config.RoutingRule{rule}, testRoutingCandidates{routingPoolID: {candidate}})

	outcome := router.Evaluate(context.Background(), RouteRequest{Country: "AU", IngressType: IngressTypeREST})
	if outcome.ErrorCode != RouteUnavailable {
		t.Fatalf("missing capability outcome = %+v, want %s", outcome, ErrorRegistry[RouteUnavailable].Code)
	}
}

func TestRouterCapacity(t *testing.T) {
	candidate := routingCandidate("full")
	candidate.ActiveRequests = candidate.MaxConcurrency
	candidate.AvailableCap = 0
	rule := config.RoutingRule{ID: "capacity", Priority: 1, Enabled: true, TargetPoolID: routingPoolID}
	router := testRouter([]config.RoutingRule{rule}, testRoutingCandidates{routingPoolID: {candidate}})

	outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if outcome.ErrorCode != ExecutorCapacityExhausted {
		t.Fatalf("capacity outcome = %+v, want %s", outcome, ErrorRegistry[ExecutorCapacityExhausted].Code)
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

	rule := config.RoutingRule{ID: "restricted", Enabled: true, TargetPoolID: routingPoolID}
	policy := config.ExecutorPool{
		ID: routingPoolID, Enabled: true, ExecutorType: routingExecutorType,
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
		policy     config.ExecutorPool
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
			router := NewRouter([]config.RoutingRule{rule}, poolPolicyMap([]config.ExecutorPool{tt.policy}), tt.candidates, NewStickyStore(nil), nil, nil)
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
