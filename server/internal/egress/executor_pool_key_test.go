package egress

import (
	"context"
	"net/netip"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorUpstreamConnectionPoolKeyIncludesIsolationFields(t *testing.T) {
	t.Parallel()

	resolver := hostResolver{
		unitTestHost: netip.MustParseAddr("203.0.113.10"),
		"other.test": netip.MustParseAddr("203.0.113.11"),
	}
	exec := NewExecutor(ExecutorOptions{Resolver: resolver})
	base := requestStart("http://unit.test:8080", &strawpb.DestinationPolicy{
		AllowedCidrs:   []string{"203.0.113.0/24"},
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL,
	})

	baseTarget, failure := parseTarget(base)
	if failure != nil {
		t.Fatalf("parseTarget() failure = %v", failure)
	}
	baseKey, failure := exec.poolKey(context.Background(), testTenantA, baseTarget, base)
	if failure != nil {
		t.Fatalf("poolKey() failure = %v", failure)
	}

	tests := map[string]struct {
		tenant string
		start  *strawpb.RequestStart
	}{
		"tenant":         {tenant: "ten_b", start: base},
		"different-host": {tenant: testTenantA, start: requestStart("http://other.test:8080", base.GetDestinationPolicy())},
		"port":           {tenant: testTenantA, start: requestStart("http://unit.test:8081", base.GetDestinationPolicy())},
		"scheme":         {tenant: testTenantA, start: requestStart("https://unit.test:8080", base.GetDestinationPolicy())},
		"fingerprint": {tenant: testTenantA, start: func() *strawpb.RequestStart {
			start := requestStart("http://unit.test:8080", base.GetDestinationPolicy())
			start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: "chrome_120"}

			return start
		}()},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			target, failure := parseTarget(tt.start)
			if failure != nil {
				t.Fatalf("parseTarget() failure = %v", failure)
			}

			key, failure := exec.poolKey(context.Background(), tt.tenant, target, tt.start)
			if failure != nil {
				t.Fatalf("poolKey() failure = %v", failure)
			}
			if key == baseKey {
				t.Fatalf("pool key for %s matched base key: %+v", name, key)
			}
		})
	}

	ipKey, failure := NewExecutor(ExecutorOptions{Resolver: hostResolver{unitTestHost: netip.MustParseAddr("203.0.113.12")}}).
		poolKey(context.Background(), testTenantA, baseTarget, base)
	if failure != nil {
		t.Fatalf("poolKey() cross-IP failure = %v", failure)
	}
	if ipKey == baseKey {
		t.Fatalf("pool key for IP change matched base key: %+v", ipKey)
	}
}
