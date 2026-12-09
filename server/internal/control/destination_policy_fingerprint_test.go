package control

import (
	"testing"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestResolveDestinationPolicy_FingerprintMismatch(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:                    config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:                   mustURL(t, "https://example.com/"),
		RequestedFingerprintProfile: "safari_99",
		MaxInjectedHeaderBytes:      1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != UnsupportedFingerprint {
		t.Fatalf("verr = %+v, want unsupported_fingerprint", verr)
	}
}

func TestFingerprintProfileDestinationPolicyAcceptsEnabledNamedProfile(t *testing.T) {
	result, verr := ResolveDestinationPolicy(DestinationPolicyRequest{
		Snapshot:                    config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:                   mustURL(t, "https://example.com/"),
		RequestedFingerprintProfile: fingerprintProfileChrome120,
		MaxInjectedHeaderBytes:      1024,
	})
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}
	if result.FingerprintProfile != fingerprintProfileChrome120 {
		t.Fatalf("fingerprint = %q, want chrome_120", result.FingerprintProfile)
	}
}

func TestResolveDestinationPolicy_FingerprintDisabledProfileRejected(t *testing.T) {
	req := DestinationPolicyRequest{
		Snapshot:                    config.Snapshot{FingerprintProfiles: fingerprintSnapshot()},
		TargetURL:                   mustURL(t, "https://example.com/"),
		RequestedFingerprintProfile: testDisabledFingerprintProfile,
		MaxInjectedHeaderBytes:      1024,
	}

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != UnsupportedFingerprint {
		t.Fatalf("verr = %+v, want unsupported_fingerprint", verr)
	}
}

func TestResolveDestinationPolicyEnabledNamedProfileDoesNotDependOnWorkerAvailability(t *testing.T) {
	t.Parallel()

	req := DestinationPolicyRequest{
		Snapshot: config.Snapshot{FingerprintProfiles: []config.FingerprintProfile{
			{Name: defaultFingerprintProfileName, ScopeType: fingerprintProfileScopeGlobal, Enabled: true, SupportedByWorker: true},
			{Name: fingerprintProfileChrome120, ScopeType: fingerprintProfileScopeGlobal, Enabled: true, SupportedByWorker: false},
		}},
		TargetURL:                   mustURL(t, "https://example.com/path"),
		RequestedFingerprintProfile: fingerprintProfileChrome120,
		MaxInjectedHeaderBytes:      1024,
	}

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("ResolveDestinationPolicy() error = %+v, want enabled named profile to survive until ordinary routing/capability filtering", verr)
	}
	if result.FingerprintProfile != fingerprintProfileChrome120 {
		t.Fatalf("fingerprint = %q, want %q", result.FingerprintProfile, fingerprintProfileChrome120)
	}
}

func TestResolveDestinationPolicy_InjectionOrderedAndSafe(t *testing.T) {
	req := preparedInjectionRequest(t, []config.InjectionPolicy{
		{ID: "b_second", Enabled: true, Operations: []config.InjectionOperation{
			{Op: "append", HeaderName: testTraceHeaderName, ValueBase64: b64("v2")},
		}},
		{ID: "a_first", Enabled: true, Operations: []config.InjectionOperation{
			{Op: testInjectionOpSet, HeaderName: "User-Agent", ValueBase64: b64("straw/1.0")},
		}},
		{ID: "c_disabled", Enabled: false, Operations: []config.InjectionOperation{
			{Op: testInjectionOpSet, HeaderName: "X-Ignored", ValueBase64: b64("nope")},
		}},
	}, 1024)

	result, verr := ResolveDestinationPolicy(req)
	if verr != nil {
		t.Fatalf("unexpected error: %+v", verr)
	}

	if len(result.InjectionOperations) != 2 {
		t.Fatalf("ops = %+v, want 2 (policy a_first before b_second, c_disabled excluded)", result.InjectionOperations)
	}

	if result.InjectionOperations[0].HeaderName != "User-Agent" || result.InjectionOperations[1].HeaderName != "X-Trace" {
		t.Fatalf("ops out of order: %+v", result.InjectionOperations)
	}
	if string(result.InjectionOperations[0].Value) != "straw/1.0" || string(result.InjectionOperations[1].Value) != "v2" {
		t.Fatalf("operation values = %q, %q; want %q, %q", result.InjectionOperations[0].Value, result.InjectionOperations[1].Value, "straw/1.0", "v2")
	}
	result.InjectionOperations[0].Value[0] = 'X'
	second, verr := ResolveDestinationPolicy(req)
	if verr != nil || string(second.InjectionOperations[0].Value) != "straw/1.0" {
		t.Fatalf("second result = %+v, %v; want isolated prepared value", second, verr)
	}
}

func TestResolveDestinationPolicy_InjectionSizeBound(t *testing.T) {
	req := preparedInjectionRequest(t, []config.InjectionPolicy{
		{ID: "p1", Enabled: true, Operations: []config.InjectionOperation{
			{Op: testInjectionOpSet, HeaderName: testInjectionHeaderName, ValueBase64: b64("this value is much too long for the tiny bound")},
		}},
	}, 8)

	_, verr := ResolveDestinationPolicy(req)
	if verr == nil || verr.Code != HeaderInjectionFailed {
		t.Fatalf("verr = %+v, want header_injection_failed", verr)
	}
}
