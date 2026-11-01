package egress

import (
	"reflect"
	"slices"
	"sort"
	"testing"

	utls "github.com/bogdanfinn/utls"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/fingerprint"
)

func TestProfileRegistryExecutableFingerprintIsExact(t *testing.T) {
	t.Parallel()

	if len(executableFingerprintProfiles) != 76 {
		t.Fatalf("executable fingerprint profiles = %d, want 76", len(executableFingerprintProfiles))
	}

	got, ok := executableFingerprintProfiles[chrome120FingerprintProfile]
	if !ok {
		t.Fatal("executable fingerprint profiles missing chrome_120")
	}
	assertClientProfileEqual(t, got, profilecatalog.MappedTLSClients["chrome_120"])
	assertClientHelloEqual(t, got.GetClientHelloID(), utls.HelloChrome_120)

	names := make([]string, 0, len(executableFingerprintProfiles))
	for name := range executableFingerprintProfiles {
		names = append(names, name)
	}
	sort.Strings(names)
	if advertised := SupportedFingerprintProfiles(); !slices.Equal(advertised, names) {
		t.Fatalf("advertised fingerprint profiles = %v, executable registry = %v", advertised, names)
	}

	if !slices.Equal(names, fingerprint.Names()) {
		t.Fatalf("executable names = %v, contract names = %v", names, fingerprint.Names())
	}

	for _, name := range []string{"baseline", "default", "firefox_121", "safari_17"} {
		if _, exists := executableFingerprintProfiles[name]; exists {
			t.Errorf("non-catalogue profile %q is executable", name)
		}
	}

	for name, profile := range executableFingerprintProfiles {
		id := profile.GetClientHelloID()
		_, err := id.ToSpec()
		if err != nil {
			_, fallbackErr := utls.UTLSIdToSpec(id)
			if fallbackErr != nil {
				t.Errorf("profile %q ClientHello spec: %v (fallback: %v)", name, err, fallbackErr)
			}
		}
	}
}

func TestProfileSessionCachesMatchPSKProfilesAndAreIsolated(t *testing.T) {
	t.Parallel()

	caches := newProfileSessionCaches()
	for name, profile := range executableFingerprintProfiles {
		_, cached := caches[name]
		if cached != supportsProfileSessionResumption(profile) {
			t.Errorf("profile %q cache present = %t, PSK capable = %t", name, cached, supportsProfileSessionResumption(profile))
		}
	}

	first := caches["chrome_144_PSK"]
	second := caches["firefox_147_PSK"]
	if first == nil || second == nil {
		t.Fatal("representative PSK profiles are missing session caches")
	}
	if first == second {
		t.Fatal("PSK profiles unexpectedly share a session cache")
	}
}

func assertClientProfileEqual(t *testing.T, got, want profilecatalog.ClientProfile) {
	t.Helper()

	gotID := got.GetClientHelloID()
	wantID := want.GetClientHelloID()
	gotContract := []any{
		gotID.Str(), gotID.Client, gotID.Version, gotID.RandomExtensionOrder,
		got.GetSettings(), got.GetSettingsOrder(),
		got.GetConnectionFlow(), got.GetPseudoHeaderOrder(), got.GetHeaderPriority(),
		got.GetPriorities(), got.GetStreamID(), got.GetAllowHTTP(),
	}
	wantContract := []any{
		wantID.Str(), wantID.Client, wantID.Version, wantID.RandomExtensionOrder,
		want.GetSettings(), want.GetSettingsOrder(),
		want.GetConnectionFlow(), want.GetPseudoHeaderOrder(), want.GetHeaderPriority(),
		want.GetPriorities(), want.GetStreamID(), want.GetAllowHTTP(),
	}
	if !reflect.DeepEqual(gotContract, wantContract) {
		t.Fatal("registry entry does not preserve the pinned profile contract")
	}
}

func assertClientHelloEqual(t *testing.T, got, want utls.ClientHelloID) {
	t.Helper()

	gotContract := []any{
		got.Str(),
		got.Client,
		got.RandomExtensionOrder,
		got.Version,
		got.Seed,
	}
	wantContract := []any{
		want.Str(),
		want.Client,
		want.RandomExtensionOrder,
		want.Version,
		want.Seed,
	}
	if !reflect.DeepEqual(gotContract, wantContract) {
		t.Fatal("chrome_120 registry entry does not equal utls.HelloChrome_120")
	}
}
