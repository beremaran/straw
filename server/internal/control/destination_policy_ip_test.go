package control

import (
	"testing"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestResolveDestinationPolicy_MetadataIPDefaultDenied(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              mustURL(t, "http://169.254.169.254/latest/meta-data"),
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied", verr)
	}
}

func TestResolveDestinationPolicy_PrivateRangeDefaultDenied(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              mustURL(t, "http://10.0.0.5/"),
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied", verr)
	}
}

func TestResolveDestinationPolicy_CIDRAllowOverridesPrivateDefault(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeCIDR, Action: destinationRuleActionAllowOverride, Enabled: true, Normalized: "10.0.0.0/8"},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "http://10.0.0.5/"), MaxInjectedHeaderBytes: 1024}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if len(result.Policy.AllowedCidrs) != 1 || result.Policy.AllowedCidrs[0] != "10.0.0.0/8" {
		t.Fatalf("allowed cidrs = %v", result.Policy.AllowedCidrs)
	}
}

func TestResolveDestinationPolicy_IPv4MappedIPv6Denied(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              mustURL(t, "http://[::ffff:169.254.169.254]/"),
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied", verr)
	}
}

func TestResolveDestinationPolicy_MetadataIPTypeCompilesToDeniedCidrs(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeMetadataIP, Action: destinationRuleActionDeny, Enabled: true, Normalized: "169.254.169.254"},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "http://169.254.169.254/"), MaxInjectedHeaderBytes: 1024}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied", verr)
	}
}

func TestResolveDestinationPolicy_PrivateRangeAllowOverrideCompilesToAllowedCidrs(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypePrivateRange, Action: destinationRuleActionAllowOverride, Enabled: true, Normalized: testPrivateRange},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "http://172.16.5.5/"), MaxInjectedHeaderBytes: 1024}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if len(result.Policy.AllowedCidrs) != 1 || result.Policy.AllowedCidrs[0] != testPrivateRange {
		t.Fatalf("allowed cidrs = %v, want [%s]", result.Policy.AllowedCidrs, testPrivateRange)
	}
}
