package egress

import (
	_ "embed"
	"fmt"
	"net/netip"
	"slices"
	"testing"

	"golang.org/x/net/http2"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/testsupport/wiretest"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/fingerprint"
)

type (
	observedClientHello = wiretest.ClientHello
	observedConformance = wiretest.Observation
	goldenKeyShare      = wiretest.KeyShare
	goldenSetting       = wiretest.Setting
)

const (
	profileObserverHost  = "profile.observer.test"
	priorityBehaviorNone = "none"
)

//go:embed testdata/chrome_120_profile_catalog_v1_15_1.json
var chrome120GoldenJSON []byte

func TestProfileConformanceChrome120MatchesGoldenOnLocalWireAndDiffersFromBaseline(t *testing.T) {
	golden := loadChrome120Golden(t)

	named := runProfileObservation(t, chrome120FingerprintProfile)
	if named.Protocol != http2.NextProtoTLS {
		t.Fatalf("named protocol = %q, want h2", named.Protocol)
	}
	if named.ServerName != profileObserverHost {
		t.Fatalf("named SNI = %q, want profile.observer.test", named.ServerName)
	}
	compareTLSObservation(t, named.Hello, golden.TLS)
	compareHTTP2Observation(t, named, golden.HTTP2)

	baseline := runProfileObservation(t, "")
	if baseline.Protocol == http2.NextProtoTLS {
		t.Fatalf("baseline negotiated h2, want baseline HTTP/1.1")
	}
	if slices.Equal(named.Hello.CipherSuites, baseline.Hello.CipherSuites) {
		t.Fatalf("named and baseline cipher suites are identical: %v", named.Hello.CipherSuites)
	}
	if slices.Equal(sortedStrings(named.Hello.Extensions), sortedStrings(baseline.Hello.Extensions)) {
		t.Fatalf("named and baseline extension sets are identical: %v", named.Hello.Extensions)
	}
	for name, same := range map[string]bool{
		"supported versions":   slices.Equal(named.Hello.SupportedVersions, baseline.Hello.SupportedVersions),
		"supported groups":     slices.Equal(named.Hello.SupportedGroups, baseline.Hello.SupportedGroups),
		"signature algorithms": slices.Equal(named.Hello.SignatureAlgorithms, baseline.Hello.SignatureAlgorithms),
		"key shares":           slices.Equal(named.Hello.KeyShares, baseline.Hello.KeyShares),
		"ALPN":                 slices.Equal(named.Hello.ALPN, baseline.Hello.ALPN),
	} {
		if same {
			t.Errorf("named and baseline %s are identical", name)
		}
	}
	if len(baseline.Settings) != 0 || baseline.ConnectionWindow != 0 || len(baseline.PseudoHeaderOrder) != 0 || len(baseline.ApplicationHeaderOrder) != 0 {
		t.Fatalf("baseline exposed profiled HTTP/2 dimensions: %+v", baseline)
	}
}

func TestProfileCatalogueRepresentativeFamiliesMatchProfileDrivenHTTP2Wire(t *testing.T) {
	t.Parallel()

	representatives := []string{
		"brave_146",
		"chrome_120",
		"firefox_120",
		"okhttp4_android_13",
		"opera_91",
		"safari_ios_17_0",
	}
	seenTLS := make(map[string]string, len(representatives))
	for _, name := range representatives {
		t.Run(name, func(t *testing.T) {
			observation := runProfileObservation(t, name)
			profile := executableFingerprintProfiles[name]
			config := newProfiledHTTP2Config(profile)

			signature := fmt.Sprintf("%v|%v|%v|%v|%v", observation.Hello.CipherSuites, observation.Hello.Extensions, observation.Hello.SupportedGroups, observation.Hello.SignatureAlgorithms, observation.Hello.ALPN)
			if previous, duplicate := seenTLS[signature]; duplicate {
				t.Fatalf("TLS wire signature duplicates representative %q", previous)
			}
			seenTLS[signature] = name

			if observation.Protocol != http2.NextProtoTLS {
				return
			}

			wantSettings := make([]goldenSetting, 0, len(config.settings))
			for _, setting := range config.settings {
				wantSettings = append(wantSettings, goldenSetting{ID: setting.ID.String(), Value: setting.Val})
			}
			if !slices.Equal(observation.Settings, wantSettings) {
				t.Fatalf("settings = %v, want %v", observation.Settings, wantSettings)
			}
			if observation.ConnectionWindow != config.connectionWindow {
				t.Fatalf("connection window = %d, want %d", observation.ConnectionWindow, config.connectionWindow)
			}
			if !slices.Equal(observation.PseudoHeaderOrder, config.pseudoHeaderOrder) {
				t.Fatalf("pseudo-header order = %v, want %v", observation.PseudoHeaderOrder, config.pseudoHeaderOrder)
			}
			if observation.PrioritySeen != (len(config.priorities) > 0) {
				t.Fatalf("priority frames seen = %t, configured = %d", observation.PrioritySeen, len(config.priorities))
			}
		})
	}
}

func TestEveryAdvertisedProfileCompletesALocalWireRequest(t *testing.T) {
	for _, name := range fingerprint.Names() {
		t.Run(name, func(t *testing.T) {
			observation := runProfileObservation(t, name)
			if observation.ServerName != profileObserverHost {
				t.Fatalf("SNI = %q, want profile.observer.test", observation.ServerName)
			}
			if len(observation.Hello.CipherSuites) == 0 {
				t.Fatal("ClientHello advertised no cipher suites")
			}
		})
	}
}

func TestPSKProfileResumesOnlyAfterReceivingASessionTicket(t *testing.T) {
	const profile = "chrome_144_PSK"

	observer := newConformanceObserverConnections(t, 2)
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{profileObserverHost: netip.MustParseAddr("127.0.0.1")},
		insecureSkipVerify: true,
	})

	first := executeProfileObservation(t, exec, observer, profile)
	if slices.Contains(first.Hello.Extensions, "pre_shared_key") {
		t.Fatal("first ClientHello advertised an empty pre-shared key")
	}

	second := executeProfileObservation(t, exec, observer, profile)
	if !slices.Contains(second.Hello.Extensions, "pre_shared_key") {
		t.Fatalf("second ClientHello extensions = %v, want pre_shared_key after session ticket", second.Hello.Extensions)
	}
}
