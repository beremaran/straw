package profilecatalog

import (
	"reflect"
	"slices"
	"sort"
	"testing"

	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

// documentedProfileNames is the pinned tls-client@v1.15.1 catalogue snapshot:
// 76 profiles, one entry per advertised fingerprint name.
var documentedProfileNames = []string{
	"brave_146", "brave_146_PSK",
	"chrome_103", "chrome_104", "chrome_105", "chrome_106", "chrome_107",
	"chrome_108", "chrome_109", "chrome_110", "chrome_111", "chrome_112",
	"chrome_116_PSK", "chrome_116_PSK_PQ", "chrome_117", "chrome_120",
	"chrome_124", "chrome_130_PSK", "chrome_131", "chrome_131_PSK",
	"chrome_133", "chrome_133_PSK", "chrome_144", "chrome_144_PSK",
	"chrome_146", "chrome_146_PSK",
	"cloudscraper",
	"confirmed_android", "confirmed_ios",
	"firefox_102", "firefox_104", "firefox_105", "firefox_106", "firefox_108",
	"firefox_110", "firefox_117", "firefox_120", "firefox_123", "firefox_132",
	"firefox_133", "firefox_135", "firefox_146_PSK", "firefox_147",
	"firefox_147_PSK", "firefox_148",
	"mesh_android", "mesh_android_2", "mesh_ios", "mesh_ios_2",
	"mms_ios", "mms_ios_2", "mms_ios_3",
	"nike_android_mobile", "nike_ios_mobile",
	"okhttp4_android_10", "okhttp4_android_11", "okhttp4_android_12",
	"okhttp4_android_13", "okhttp4_android_7", "okhttp4_android_8",
	"okhttp4_android_9",
	"opera_89", "opera_90", "opera_91",
	"safari_15_6_1", "safari_16_0", "safari_ios_15_5", "safari_ios_15_6",
	"safari_ios_16_0", "safari_ios_17_0", "safari_ios_18_0", "safari_ios_18_5",
	"safari_ios_26_0", "safari_ipad_15_6",
	"zalando_android_mobile", "zalando_ios_mobile",
}

func TestMappedTLSClientsMatchesDocumentedCatalogue(t *testing.T) {
	t.Parallel()

	got := make([]string, 0, len(MappedTLSClients))
	for name := range MappedTLSClients {
		if name == "" {
			t.Fatal("catalogue contains an empty profile name")
		}
		got = append(got, name)
	}
	sort.Strings(got)

	if len(got) != 76 {
		t.Fatalf("catalogue has %d profiles, want 76", len(got))
	}
	if !slices.Equal(got, documentedProfileNames) {
		t.Fatalf("catalogue names = %v, want the documented 76-profile set", got)
	}
}

func TestDefaultClientProfileIsChrome146(t *testing.T) {
	t.Parallel()

	want := MappedTLSClients["chrome_146"]
	if !reflect.DeepEqual(profileContract(DefaultClientProfile), profileContract(want)) {
		t.Fatal("DefaultClientProfile is not the chrome_146 catalogue entry")
	}
}

func TestEveryProfileClientHelloResolvesToConcreteSpec(t *testing.T) {
	t.Parallel()

	for name, profile := range MappedTLSClients {
		id := profile.GetClientHelloID()
		if id.Client == "" || id.Version == "" {
			t.Errorf("profile %q ClientHello ID has empty client/version (%q/%q)", name, id.Client, id.Version)
			continue
		}

		// Same resolution order the egress registry uses: the pinned snapshot
		// carries inline spec factories for custom profiles and delegates the
		// browser constants to the pinned utls fork.
		spec, err := id.ToSpec()
		if err != nil {
			spec, err = tls.UTLSIdToSpec(id)
		}
		if err != nil {
			t.Errorf("profile %q ClientHello spec: %v", name, err)
			continue
		}
		if len(spec.CipherSuites) == 0 {
			t.Errorf("profile %q resolved spec has no cipher suites", name)
		}
		if len(spec.Extensions) == 0 {
			t.Errorf("profile %q resolved spec has no extensions", name)
		}
	}
}

func TestProfileHTTP2DataIsInternallyConsistent(t *testing.T) {
	t.Parallel()

	pseudoHeaders := []string{":method", ":authority", ":scheme", ":path"}

	for name, profile := range MappedTLSClients {
		settings := profile.GetSettings()
		order := profile.GetSettingsOrder()
		if len(order) != len(settings) {
			t.Errorf("profile %q settings order has %d entries, settings map has %d keys", name, len(order), len(settings))
			continue
		}
		inMap := make(map[http2.SettingID]bool, len(settings))
		for id := range settings {
			inMap[id] = true
		}
		seen := make(map[http2.SettingID]bool, len(order))
		for _, id := range order {
			if !inMap[id] {
				t.Errorf("profile %q settings order contains %v, absent from the settings map", name, id)
			}
			if seen[id] {
				t.Errorf("profile %q settings order lists %v more than once", name, id)
			}
			seen[id] = true
		}

		gotPseudo := slices.Clone(profile.GetPseudoHeaderOrder())
		wantPseudo := slices.Clone(pseudoHeaders)
		sort.Strings(gotPseudo)
		sort.Strings(wantPseudo)
		if !slices.Equal(gotPseudo, wantPseudo) {
			t.Errorf("profile %q pseudo-header order = %v, want a permutation of %v", name, profile.GetPseudoHeaderOrder(), pseudoHeaders)
		}
	}
}

func profileContract(profile ClientProfile) []any {
	id := profile.GetClientHelloID()

	return []any{
		id.Str(), id.Client, id.Version, id.RandomExtensionOrder,
		profile.GetSettings(), profile.GetSettingsOrder(),
		profile.GetConnectionFlow(), profile.GetPseudoHeaderOrder(),
		profile.GetHeaderPriority(), profile.GetPriorities(),
		profile.GetStreamID(), profile.GetAllowHTTP(),
	}
}
