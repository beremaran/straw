package egress

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"sort"
	"testing"

	"golang.org/x/net/http2"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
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

// The golden fixture defines the expected TLS and HTTP/2 wire contract.
var (
	//go:embed testdata/chrome_120_profile_catalog_v1_15_1.json
	chrome120GoldenJSON []byte
)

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
		InsecureSkipVerify: true,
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

type chrome120Golden struct {
	TLS   goldenTLS   `json:"tls"`
	HTTP2 goldenHTTP2 `json:"http2"`
}

type goldenTLS struct {
	CipherSuites        []string         `json:"cipher_suites"`
	Extensions          []string         `json:"extensions"`
	SupportedVersions   []string         `json:"supported_versions"`
	SupportedGroups     []string         `json:"supported_groups"`
	SignatureAlgorithms []string         `json:"signature_algorithms"`
	KeyShares           []goldenKeyShare `json:"key_shares"`
	ALPN                []string         `json:"alpn"`
}

type goldenHTTP2 struct {
	Settings               []goldenSetting `json:"settings"`
	ConnectionWindowUpdate uint32          `json:"connection_window_update"`
	PseudoHeaderOrder      []string        `json:"pseudo_header_order"`
	PriorityBehavior       string          `json:"priority_behavior"`
	ApplicationHeaderOrder []string        `json:"application_header_order"`
}

func loadChrome120Golden(t *testing.T) chrome120Golden {
	t.Helper()

	var golden struct {
		TLS   goldenTLS   `json:"tls"`
		HTTP2 goldenHTTP2 `json:"http2"`
	}
	err := json.Unmarshal(chrome120GoldenJSON, &golden)
	if err != nil {
		t.Fatalf("decode chrome_120 golden: %v", err)
	}

	return chrome120Golden{TLS: golden.TLS, HTTP2: golden.HTTP2}
}

func compareTLSObservation(t *testing.T, got observedClientHello, want goldenTLS) {
	t.Helper()

	if !slices.Equal(got.CipherSuites, want.CipherSuites) {
		t.Fatalf("cipher suites = %v, want %v", got.CipherSuites, want.CipherSuites)
	}
	if !slices.Equal(sortedStrings(got.Extensions), sortedStrings(want.Extensions)) {
		t.Fatalf("normalized extension set = %v, want %v", got.Extensions, want.Extensions)
	}
	if !slices.Equal(got.SupportedVersions, want.SupportedVersions) {
		t.Fatalf("supported versions = %v, want %v", got.SupportedVersions, want.SupportedVersions)
	}
	if !slices.Equal(got.SupportedGroups, want.SupportedGroups) {
		t.Fatalf("supported groups = %v, want %v", got.SupportedGroups, want.SupportedGroups)
	}
	if !slices.Equal(got.SignatureAlgorithms, want.SignatureAlgorithms) {
		t.Fatalf("signature algorithms = %v, want %v", got.SignatureAlgorithms, want.SignatureAlgorithms)
	}
	if !slices.Equal(got.KeyShares, want.KeyShares) {
		t.Fatalf("key shares = %v, want %v", got.KeyShares, want.KeyShares)
	}
	if !slices.Equal(got.ALPN, want.ALPN) {
		t.Fatalf("ALPN = %v, want %v", got.ALPN, want.ALPN)
	}
}

func compareHTTP2Observation(t *testing.T, got observedConformance, want goldenHTTP2) {
	t.Helper()

	if !slices.Equal(got.Settings, want.Settings) {
		t.Fatalf("HTTP/2 settings = %v, want %v", got.Settings, want.Settings)
	}
	if got.ConnectionWindow != want.ConnectionWindowUpdate {
		t.Fatalf("HTTP/2 connection window = %d, want %d", got.ConnectionWindow, want.ConnectionWindowUpdate)
	}
	if !slices.Equal(got.PseudoHeaderOrder, want.PseudoHeaderOrder) {
		t.Fatalf("pseudo-header order = %v, want %v", got.PseudoHeaderOrder, want.PseudoHeaderOrder)
	}
	if want.PriorityBehavior == priorityBehaviorNone && got.PrioritySeen {
		t.Fatal("profile sent an unexpected HTTP/2 priority frame")
	}
	if !slices.Equal(got.ApplicationHeaderOrder, want.ApplicationHeaderOrder) {
		t.Fatalf("application header order = %v, want %v", got.ApplicationHeaderOrder, want.ApplicationHeaderOrder)
	}
}

func newConformanceObserver(t *testing.T) *wiretest.Observer {
	return newConformanceObserverConnections(t, 1)
}

func newConformanceObserverConnections(t *testing.T, connections int) *wiretest.Observer {
	return wiretest.NewObserver(t, connections, []string{http2.NextProtoTLS, profileHTTP11})
}

func runProfileObservation(t *testing.T, fingerprint string) observedConformance {
	t.Helper()

	observer := newConformanceObserver(t)
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{profileObserverHost: netip.MustParseAddr("127.0.0.1")},
		InsecureSkipVerify: true,
	})

	return executeProfileObservation(t, exec, observer, fingerprint)
}

func executeProfileObservation(t *testing.T, exec *Executor, observer *wiretest.Observer, fingerprint string) observedConformance {
	t.Helper()

	start := requestStart(
		fmt.Sprintf("https://%s:%d/", profileObserverHost, observer.Port()),
		directPolicy(true),
	)
	start.Method = http.MethodGet
	start.Headers = []*strawpb.Header{
		{Name: "user-agent", Value: []byte("profile-conformance")},
		{Name: "accept", Value: []byte("*/*")},
	}
	start.InjectionOperations = nil
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: fingerprint}

	frames := exec.Execute(context.Background(), start, nil, 1, nil)
	errFrame := terminalErrorOrNil(frames)
	if errFrame != nil {
		observation := observer.Wait(t)
		t.Fatalf("%q profile request error = %#v; observer = %+v", fingerprint, errFrame, observation)
	}

	return observer.Wait(t)
}

func sortedStrings(values []string) []string {
	clone := slices.Clone(values)
	sort.Strings(clone)

	return clone
}
