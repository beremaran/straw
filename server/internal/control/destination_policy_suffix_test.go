package control

import (
	"net/url"
	"strings"
	"testing"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestResolveDestinationPolicy_CNameRuleCompiledNotEvaluated(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeCNAMESuffix, Action: destinationRuleActionDeny, Enabled: true, Normalized: testCNAMESuffix},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "https://public.example.com/"), MaxInjectedHeaderBytes: 1024}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if len(result.Policy.DeniedCnameSuffixes) != 1 || result.Policy.DeniedCnameSuffixes[0] != testCNAMESuffix {
		t.Fatalf("denied cname suffixes = %v", result.Policy.DeniedCnameSuffixes)
	}
}

func TestResolveDestinationPolicy_HostSuffixDeniesSubdomain(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeHostSuffix, Action: destinationRuleActionDeny, Enabled: true, Normalized: "blocked.example.net"},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "https://api.blocked.example.net/"), MaxInjectedHeaderBytes: 1024}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied for a subdomain of a denied host_suffix", verr)
	}
}

func TestResolveDestinationPolicy_HostSuffixAllowOverrideCancelsBundleEntry(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeHostSuffix, Action: destinationRuleActionDeny, Enabled: true, Normalized: "shared.example.net"},
			{RuleType: destinationRuleTypeHostSuffix, Action: destinationRuleActionAllowOverride, Enabled: true, Normalized: "shared.example.net"},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "https://api.shared.example.net/"), MaxInjectedHeaderBytes: 1024}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if len(result.Policy.DeniedHostSuffixes) != 0 {
		t.Fatalf("denied host suffixes = %v, want none: allow_override must cancel the overridden entry so Egress doesn't re-deny the host Control just approved", result.Policy.DeniedHostSuffixes)
	}
}

func TestResolveDestinationPolicy_CnameSuffixAllowOverrideCancelsBundleEntry(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeCNAMESuffix, Action: destinationRuleActionDeny, Enabled: true, Normalized: testCNAMESuffix},
			{RuleType: destinationRuleTypeCNAMESuffix, Action: destinationRuleActionAllowOverride, Enabled: true, Normalized: testCNAMESuffix},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "https://public.example.com/"), MaxInjectedHeaderBytes: 1024}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if len(result.Policy.DeniedCnameSuffixes) != 0 {
		t.Fatalf("denied cname suffixes = %v, want none after allow_override cancellation", result.Policy.DeniedCnameSuffixes)
	}
}

func TestResolveDestinationPolicy_NonASCIIHostRejected(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              &url.URL{Scheme: urlSchemeHTTPS, Host: "xn--\xc3\xa9.example.com"},
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != InvalidRequest {
		t.Fatalf("verr = %+v, want invalid_request", verr)
	}
}

func TestResolveDestinationPolicy_PublicSafeErrorDetails(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              mustURL(t, "http://169.254.169.254/secret-path?token=abc"),
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil {
		t.Fatalf("expected denial")
	}

	if strings.Contains(verr.Message, "169.254.169.254") || strings.Contains(verr.Message, "secret-path") {
		t.Fatalf("message leaks raw target: %q", verr.Message)
	}

	for k, v := range verr.Details {
		if strings.Contains(v, "169.254.169.254") || strings.Contains(v, "secret-path") {
			t.Fatalf("details[%q] leaks raw target: %q", k, v)
		}
	}
}
