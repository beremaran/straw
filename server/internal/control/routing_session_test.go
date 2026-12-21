package control

import (
	"context"
	"testing"

	"github.com/beremaran/straw/server/internal/config"
)

func TestCachedSnapshotIndexesPoolsPreservingUpstreamProxy(t *testing.T) {
	t.Parallel()

	const proxyID = "proxy-profile"
	snapshot := config.NewSnapshot(1)
	snapshot.ExecutorPools = []config.ExecutorPool{
		{ID: "direct", Enabled: true},
		{ID: "proxy", Enabled: true, UpstreamProxy: &config.ExecutorPoolUpstreamProxy{ID: proxyID, TrustedRemoteResolution: true}},
	}
	cached, err := prepareCachedSnapshot(snapshot)
	if err != nil {
		t.Fatalf("prepareCachedSnapshot() error = %v", err)
	}
	if len(cached.poolPolicies) != 2 {
		t.Fatalf("pool policies = %+v", cached.poolPolicies)
	}
	if cached.poolPolicies["direct"].UpstreamProxy != nil {
		t.Fatalf("direct policy = %+v", cached.poolPolicies["direct"])
	}
	proxy := cached.poolPolicies["proxy"]
	if proxy.UpstreamProxy == nil || proxy.UpstreamProxy.ID != proxyID || !proxy.UpstreamProxy.TrustedRemoteResolution {
		t.Fatalf("proxy policy = %+v", proxy)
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
	rule := config.RoutingRule{ID: "rr-route", Enabled: true, TargetPoolID: routingPoolID}
	policy := config.ExecutorPool{ID: routingPoolID, Enabled: true}
	candidates := testRoutingCandidates{routingPoolID: {routingCandidate(workerA), routingCandidate(workerB)}}
	router := NewRouter([]config.RoutingRule{rule}, poolPolicyMap([]config.ExecutorPool{policy}), candidates, NewStickyStore(nil), nil, nil)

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
