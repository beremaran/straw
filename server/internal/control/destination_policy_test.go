package control

import (
	"encoding/base64"
	"errors"
	"net/url"
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

const (
	fingerprintProfileChrome120    = "chrome_120"
	fingerprintProfileScopeGlobal  = "global"
	testInjectionOpSet             = "set"
	testInjectionHeaderName        = "X-Foo"
	testTraceHeaderName            = "X-Trace"
	testDisabledFingerprintProfile = "disabled_profile"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse url %q: %v", raw, err)
	}

	return u
}

func fingerprintSnapshot() []config.FingerprintProfile {
	return []config.FingerprintProfile{
		{Name: defaultFingerprintProfileName, ScopeType: fingerprintProfileScopeGlobal},
		{Name: fingerprintProfileChrome120, ScopeType: fingerprintProfileScopeGlobal, Enabled: true, SupportedByWorker: true},
		{Name: testDisabledFingerprintProfile, ScopeType: fingerprintProfileScopeGlobal, Enabled: false, SupportedByWorker: true},
	}
}
func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
func preparedInjectionRequest(t *testing.T, policies []config.InjectionPolicy, maxBytes uint64) DestinationPolicyRequest {
	t.Helper()

	snapshot := config.NewSnapshot(1)
	snapshot.InjectionPolicies = policies
	prepared, err := config.PrepareSnapshot(snapshot)
	if err != nil {
		t.Fatalf("PrepareSnapshot() error = %v", err)
	}
	cached, err := prepareCachedSnapshot(prepared)
	if err != nil {
		t.Fatalf("prepareCachedSnapshot() error = %v", err)
	}

	return DestinationPolicyRequest{
		Snapshot: prepared, injectionOperations: cached.injectionOperations,
		TargetURL: mustURL(t, "https://example.com/"), MaxInjectedHeaderBytes: maxBytes,
	}
}

func TestResolveDestinationPolicy_AllowsOrdinaryPublicHost(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:               config.Snapshot{ConfigVersion: 3, FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:              mustURL(t, "https://example.com/path"),
		MaxInjectedHeaderBytes: 1024,
	}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if result.Policy.ResolutionMode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL {
		t.Fatalf("resolution mode = %v, want DIRECT_LOCAL", result.Policy.ResolutionMode)
	}

	if result.FingerprintProfile != baselineFingerprintProfileName {
		t.Fatalf("fingerprint = %q, want baseline", result.FingerprintProfile)
	}
}

func TestResolveDestinationPolicy_DefaultAliasUsesBaselineWithDisabledDurableRow(t *testing.T) {
	t.Parallel()

	result, verr := ResolveDestinationPolicy(DestinationPolicyRequest{
		Snapshot:                    config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:                   mustURL(t, "https://example.com/path"),
		RequestedFingerprintProfile: defaultFingerprintProfileName,
		MaxInjectedHeaderBytes:      1024,
	})
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}
	if result.FingerprintProfile != baselineFingerprintProfileName {
		t.Fatalf("fingerprint = %q, want baseline", result.FingerprintProfile)
	}
}

func TestResolveDestinationPolicy_HostDenyNormalization(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeHost, Action: destinationRuleActionDeny, Enabled: true, Normalized: "blocked.example.com"},
		},
	}

	req := DestinationPolicyRequest{
		Snapshot:               snap,
		TargetURL:              mustURL(t, "https://Blocked.Example.Com./path"),
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied", verr)
	}
}

func TestResolveDestinationPolicy_IDNAHostDenyNormalization(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeHost, Action: destinationRuleActionDeny, Enabled: true, Normalized: "xn--pple-43d.com"},
		},
	}

	req := DestinationPolicyRequest{
		Snapshot:               snap,
		TargetURL:              mustURL(t, "https://аpple.com/path"),
		MaxInjectedHeaderBytes: 1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != DestinationDenied {
		t.Fatalf("verr = %+v, want destination_denied", verr)
	}
}

func TestValidateRequestRejectsInvalidIDNAHost(t *testing.T) {
	_, err := ValidateRequest([]byte(`{"method":"GET","url":"https://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.com/","timeout_ms":5000}`), 1<<20, 5000)
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Code != InvalidRequest {
		t.Fatalf("ValidateRequest() error = %#v, want invalid_request", err)
	}
}

func TestResolveDestinationPolicy_HostAllowOverride(t *testing.T) {
	snap := config.Snapshot{
		FingerprintProfiles: fingerprintSnapshot(),
		DestinationRules: []config.DestinationRule{
			{RuleType: destinationRuleTypeHost, Action: destinationRuleActionDeny, Enabled: true, Normalized: "shared.example.com"},
			{RuleType: destinationRuleTypeHost, Action: destinationRuleActionAllowOverride, Enabled: true, Normalized: "shared.example.com"},
		},
	}

	req := DestinationPolicyRequest{Snapshot: snap, TargetURL: mustURL(t, "https://shared.example.com/"), MaxInjectedHeaderBytes: 1024}

	_, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}
}
