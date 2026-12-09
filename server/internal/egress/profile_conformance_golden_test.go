package egress

import (
	_ "embed"
	"encoding/json"
	"slices"
	"testing"
)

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
