package control

import (
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestResolveDestinationPolicy_UpstreamProxyUntrustedRejected(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              mustURL(t, "https://example.com/"),
		UpstreamProxyEnabled:   true,
		UpstreamProxyTrusted:   false,
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied", verr)
	}
}

func TestResolveDestinationPolicy_UpstreamProxyTrustedResolvesRemoteMode(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              mustURL(t, "https://example.com/"),
		UpstreamProxyEnabled:   true,
		UpstreamProxyTrusted:   true,
		MaxInjectedHeaderBytes: 1024,
	}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if result.Policy.ResolutionMode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		t.Fatalf("resolution mode = %v, want UPSTREAM_PROXY_REMOTE", result.Policy.ResolutionMode)
	}
}
