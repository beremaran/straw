package control

import (
	"context"
	"testing"

	"github.com/beremaran/straw/server/internal/config"
)

func TestRouterCountryMatchingIsCaseInsensitive(t *testing.T) {
	t.Parallel()

	candidate := routingCandidate("case-worker")
	candidate.Countries = []string{"au"}
	candidate.Regions = []string{routingRegion}
	candidate.IPTypes = []string{routingIPType}

	rule := config.RoutingRule{
		ID: "country-case", Priority: 1, Enabled: true, TargetPoolID: routingPoolID,
		Match: config.MatchConditions{Country: "AU", Region: routingRegion, IPType: routingIPType},
	}
	policy := config.ExecutorPool{
		ID: routingPoolID, Enabled: true, ExecutorType: routingExecutorType,
		AllowedCountries: []string{"au"}, AllowedRegions: []string{routingRegion}, AllowedIPTypes: []string{routingIPType},
	}
	router := NewRouter([]config.RoutingRule{rule}, poolPolicyMap([]config.ExecutorPool{policy}), testRoutingCandidates{routingPoolID: {candidate}}, NewStickyStore(nil), nil, nil)

	outcome := router.Evaluate(context.Background(), RouteRequest{
		Country: "au", Region: routingRegion, IPType: routingIPType, IngressType: IngressTypeREST,
	})
	if !outcome.OK || outcome.WorkerID != "case-worker" {
		t.Fatalf("case-insensitive outcome = %+v, want case-worker", outcome)
	}
}
