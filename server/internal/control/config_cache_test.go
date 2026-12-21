package control

import (
	"context"
	"net/url"
	"sync"
	"testing"

	"github.com/beremaran/straw/server/internal/config"
)

const (
	configCacheOriginal = "original"
	configCacheCIDR     = "198.51.100.0/24"
	configCachePoolA    = "pool-a"
	configCachePoolB    = "pool-b"
)

func TestConfigCacheSnapshotAndPreparedPolicyAreIsolated(t *testing.T) {
	snapshot := config.NewSnapshot(1)
	snapshot.ExecutorPools = []config.ExecutorPool{{ID: configCachePoolA, ExecutorType: errorCategoryEgress, Enabled: true, Tags: []string{configCacheOriginal}}}
	snapshot.RoutingRules = []config.RoutingRule{{
		ID: "route-a", Enabled: true, TargetPoolID: configCachePoolA, Match: config.MatchConditions{Tags: []string{configCacheOriginal}},
	}}
	snapshot.DestinationRules = []config.DestinationRule{{
		ID: "deny-cidr", RuleType: destinationRuleTypeCIDR, Action: destinationRuleActionDeny, Enabled: true, Normalized: configCacheCIDR,
	}}
	cache := NewConfigCache(snapshot)

	snapshot.ExecutorPools[0].Tags[0] = "caller"
	snapshot.RoutingRules[0].Match.Tags[0] = "caller"
	snapshot.DestinationRules[0].Normalized = "203.0.113.0/24"
	if got := cache.Snapshot().ExecutorPools[0].Tags[0]; got != configCacheOriginal {
		t.Fatalf("cached pool tag = %q, want original", got)
	}

	returned := cache.Snapshot()
	returned.ExecutorPools[0].Tags[0] = "returned"
	returned.RoutingRules[0].Match.Tags[0] = "returned"
	if got := cache.Snapshot().RoutingRules[0].Match.Tags[0]; got != configCacheOriginal {
		t.Fatalf("cached routing tag = %q after caller mutation, want original", got)
	}
	if got := cache.Version(); got != 1 {
		t.Fatalf("cache version = %d, want 1", got)
	}

	target, err := url.Parse("https://www.example.com/")
	if err != nil {
		t.Fatal(err)
	}
	resolve := func() *DestinationPolicyResult {
		result, verr := ResolveDestinationPolicy(DestinationPolicyRequest{
			Snapshot: cache.Snapshot(), compiledPolicy: &cache.load().destinationPolicy, TargetURL: target,
		})
		if verr != nil {
			t.Fatalf("resolve destination policy: %v", verr)
		}

		return result
	}
	first := resolve()
	if len(first.Policy.DeniedCidrs) != 1 || first.Policy.DeniedCidrs[0] != configCacheCIDR {
		t.Fatalf("denied CIDRs = %v, want original compiled CIDR", first.Policy.DeniedCidrs)
	}
	first.Policy.DeniedCidrs[0] = "203.0.113.0/24"
	second := resolve()
	if got := second.Policy.DeniedCidrs[0]; got != configCacheCIDR {
		t.Fatalf("cached denied CIDR = %q after policy mutation, want original", got)
	}
}

func TestConfigCacheReplacementPublishesCoherentRoutingState(t *testing.T) {
	first := config.NewSnapshot(1)
	first.ExecutorPools = []config.ExecutorPool{{ID: configCachePoolA, ExecutorType: errorCategoryEgress, Enabled: true}}
	first.RoutingRules = []config.RoutingRule{{ID: "route-a", Enabled: true, TargetPoolID: configCachePoolA}}
	second := config.NewSnapshot(2)
	second.ExecutorPools = []config.ExecutorPool{{ID: configCachePoolB, ExecutorType: errorCategoryEgress, Enabled: true}}
	second.RoutingRules = []config.RoutingRule{{ID: "route-b", Enabled: true, TargetPoolID: configCachePoolB}}

	cache := NewConfigCache(first)
	workers := testRoutingCandidates{
		configCachePoolA: {routingCandidate("worker-a")},
		configCachePoolB: {routingCandidate("worker-b")},
	}
	dispatcher := testDispatcher(t, RequestDispatcherOptions{Workers: workers, Sticky: NewStickyStore(nil)})
	in := DispatchInput{
		Identity: Identity{APIKeyID: deploymentIdentityID, ScopeType: ScopeDeployment},
		Request:  &ValidatedRequest{URL: &url.URL{Scheme: "https", Host: routingHost}, IngressType: IngressTypeREST},
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 1000 {
			var err error
			if i%2 == 0 {
				err = cache.Replace(second)
			} else {
				err = cache.Replace(first)
			}
			if err != nil {
				t.Errorf("Replace() error = %v, want nil", err)

				return
			}
		}
	})
	for range 4 {
		wg.Go(func() {
			for range 250 {
				snapshot := cache.load()
				outcome := dispatcher.route(context.Background(), in, snapshot, workers)
				if !outcome.OK {
					t.Errorf("route outcome = %+v, want a selected worker", outcome)

					return
				}
				if snapshot.config.ConfigVersion == 1 && (outcome.PoolID != configCachePoolA || outcome.WorkerID != proxyTestWorkerA) {
					t.Errorf("version 1 route = %+v, want pool-a and worker-a", outcome)

					return
				}
				if snapshot.config.ConfigVersion == 2 && (outcome.PoolID != configCachePoolB || outcome.WorkerID != routingWorkerB) {
					t.Errorf("version 2 route = %+v, want pool-b and worker-b", outcome)

					return
				}
			}
		})
	}
	wg.Wait()
}
