package config

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const (
	testSnapshotInjectionHeaderName = "X-Test"
	testPreparedInjectionValue      = "value"
	testDestinationHostRuleID       = "host-rule"
)

const validUpstreamProxySnapshotCase = "valid"

func validRuntimeSnapshot() Snapshot {
	s := NewSnapshot(1)
	s.ExecutorPools = []ExecutorPool{{ID: DefaultPoolID, ExecutorType: "egress", Enabled: true}}
	s.RoutingRules = []RoutingRule{{ID: "default", Enabled: true, TargetPoolID: DefaultPoolID}}

	return s
}

func TestPrepareSnapshotRejectsUnknownRoutePool(t *testing.T) {
	t.Parallel()
	s := validRuntimeSnapshot()
	s.RoutingRules[0].TargetPoolID = "missing"
	_, err := PrepareSnapshot(s)
	if !errors.Is(err, ErrInvalidSnapshot) {
		t.Fatalf("PrepareSnapshot() error = %v, want ErrInvalidSnapshot", err)
	}
}

func TestPrepareSnapshotAcceptsDeploymentPolicy(t *testing.T) {
	t.Parallel()
	_, err := PrepareSnapshot(validRuntimeSnapshot())
	if err != nil {
		t.Fatalf("PrepareSnapshot() error = %v", err)
	}
}

func TestPrepareSnapshotRejectsInvalidInjectionHeaderFields(t *testing.T) {
	t.Parallel()

	for name, operation := range map[string]InjectionOperation{
		"invalid name":       {Op: injectionOpSet, HeaderName: "X Bad", ValueBase64: "eA=="},
		"control byte value": {Op: injectionOpSet, HeaderName: "X-Test", ValueBase64: "AA=="},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			snapshot := validRuntimeSnapshot()
			snapshot.InjectionPolicies = []InjectionPolicy{{ID: "p", Enabled: true, Operations: []InjectionOperation{operation}}}
			_, err := PrepareSnapshot(snapshot)
			if !errors.Is(err, ErrInvalidSnapshot) {
				t.Fatalf("PrepareSnapshot() error = %v, want ErrInvalidSnapshot", err)
			}
		})
	}
}

func TestPrepareSnapshotRejectsDeniedInjectionHeaders(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"hOsT", "Content-Length", "Transfer-Encoding", "Connection", "PROXY-authorization", "X-Straw-Internal"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			snapshot := validRuntimeSnapshot()
			snapshot.InjectionPolicies = []InjectionPolicy{{ID: "p", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: name, ValueBase64: "eA=="}}}}
			_, err := PrepareSnapshot(snapshot)
			if !errors.Is(err, ErrInvalidSnapshot) {
				t.Fatalf("PrepareSnapshot() error = %v, want ErrInvalidSnapshot", err)
			}
		})
	}
}

func TestPrepareSnapshotUpstreamProxy(t *testing.T) {
	t.Parallel()

	for name, upstreamProxy := range map[string]*ExecutorPoolUpstreamProxy{
		validUpstreamProxySnapshotCase: {ID: "brightdata-resi", TrustedRemoteResolution: true},
		"untrusted":                    {ID: "brightdata-resi"},
		"empty id":                     {TrustedRemoteResolution: true},
		"invalid id":                   {ID: "bad proxy", TrustedRemoteResolution: true},
		"oversized id":                 {ID: strings.Repeat("x", maxSnapshotListBytes+1), TrustedRemoteResolution: true},
	} {
		t.Run(name, func(t *testing.T) {
			s := validRuntimeSnapshot()
			s.ExecutorPools[0].UpstreamProxy = upstreamProxy

			_, err := PrepareSnapshot(s)
			if name == validUpstreamProxySnapshotCase && err != nil {
				t.Fatalf("PrepareSnapshot() error = %v", err)
			}
			if name != validUpstreamProxySnapshotCase && !errors.Is(err, ErrInvalidSnapshot) {
				t.Fatalf("PrepareSnapshot() error = %v, want ErrInvalidSnapshot", err)
			}
		})
	}

	s := validRuntimeSnapshot()
	s.ExecutorPools[0].UpstreamProxy = &ExecutorPoolUpstreamProxy{ID: "shared", TrustedRemoteResolution: true}
	s.ExecutorPools = append(s.ExecutorPools, ExecutorPool{ID: "secondary", ExecutorType: "egress", Enabled: true, UpstreamProxy: &ExecutorPoolUpstreamProxy{ID: "shared", TrustedRemoteResolution: true}})
	_, err := PrepareSnapshot(s)
	if err != nil {
		t.Fatalf("PrepareSnapshot() with shared profile error = %v", err)
	}
}

func TestExecutorPoolUpstreamProxyStrictJSON(t *testing.T) {
	t.Parallel()

	decoder := json.NewDecoder(strings.NewReader(`{"id":"proxy-pool","executor_type":"egress","upstream_proxy":{"id":"profile","trusted_remote_resolution":true,"endpoint":"http://not-allowed:8080"}}`))
	decoder.DisallowUnknownFields()

	var pool ExecutorPool
	err := decoder.Decode(&pool)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("Decode() error = %v, want unknown field", err)
	}
}

func TestSnapshotCloneIsolatesExecutorPoolUpstreamProxy(t *testing.T) {
	t.Parallel()

	s := validRuntimeSnapshot()
	s.ExecutorPools[0].UpstreamProxy = &ExecutorPoolUpstreamProxy{ID: "profile", TrustedRemoteResolution: true}
	cloned := s.Clone()
	cloned.ExecutorPools[0].UpstreamProxy.ID = "changed"
	cloned.ExecutorPools[0].UpstreamProxy.TrustedRemoteResolution = false

	if s.ExecutorPools[0].UpstreamProxy.ID != "profile" || !s.ExecutorPools[0].UpstreamProxy.TrustedRemoteResolution {
		t.Fatalf("Clone() mutated source upstream proxy: %+v", s.ExecutorPools[0].UpstreamProxy)
	}
	if cloned.ExecutorPools[0].UpstreamProxy == s.ExecutorPools[0].UpstreamProxy {
		t.Fatal("Clone() retained upstream proxy pointer")
	}
}

func TestPrepareSnapshotNormalizesDestinationRulesAndReplacesDerivedValues(t *testing.T) {
	t.Parallel()

	s := validRuntimeSnapshot()
	s.DestinationRules = []DestinationRule{
		{ID: testDestinationHostRuleID, RuleType: destinationRuleTypeHost, Action: destinationRuleActionDeny, Enabled: true, RawPattern: "BÜCHER.Example.", Normalized: "stale"},
		{ID: "suffix-rule", RuleType: destinationRuleTypeHostSuffix, Action: destinationRuleActionDeny, Enabled: true, RawPattern: "*.Example.COM"},
		{ID: "cidr-rule", RuleType: destinationRuleTypeCIDR, Action: destinationRuleActionDeny, Enabled: true, RawPattern: "192.168.1.42/24"},
		{ID: "ip-rule", RuleType: destinationRuleTypeIP, Action: destinationRuleActionDeny, Enabled: true, RawPattern: "192.0.2.1"},
		{ID: "cname-rule", RuleType: destinationRuleTypeCNAMESuffix, Action: destinationRuleActionDeny, Enabled: true, RawPattern: ".Cdn.Example"},
		{ID: "private-rule", RuleType: destinationRuleTypePrivateRange, Action: destinationRuleActionDeny, Enabled: true, RawPattern: "10.0.0.0/8"},
		{ID: "metadata-rule", RuleType: destinationRuleTypeMetadataIP, Action: destinationRuleActionDeny, Enabled: true, RawPattern: "169.254.169.254"},
	}

	prepared, err := PrepareSnapshot(s)
	if err != nil {
		t.Fatalf("PrepareSnapshot() error = %v", err)
	}
	want := []DestinationRule{
		{ID: testDestinationHostRuleID, Normalized: "xn--bcher-kva.example"},
		{ID: "suffix-rule", Normalized: "example.com"},
		{ID: "cidr-rule", Normalized: "192.168.1.0/24"},
		{ID: "ip-rule", Normalized: "192.0.2.1"},
		{ID: "cname-rule", Normalized: "cdn.example"},
		{ID: "private-rule", Normalized: "10.0.0.0/8"},
		{ID: "metadata-rule", Normalized: "169.254.169.254"},
	}
	for i, rule := range prepared.DestinationRules {
		if rule.ID != want[i].ID || rule.Normalized != want[i].Normalized {
			t.Fatalf("rule %q = %+v, want derived value from %+v", rule.ID, rule, want[i])
		}
	}
}

func TestPrepareSnapshotRejectsNormalizedOnlyDestinationInput(t *testing.T) {
	t.Parallel()

	s := validRuntimeSnapshot()
	s.DestinationRules = []DestinationRule{{
		ID: testDestinationHostRuleID, RuleType: destinationRuleTypeHost, Action: destinationRuleActionDeny, Enabled: true, Normalized: "blocked.example",
	}}

	_, err := PrepareSnapshot(s)
	if !errors.Is(err, ErrInvalidSnapshot) {
		t.Fatalf("PrepareSnapshot() error = %v, want normalized-only input rejected", err)
	}

	legacyJSON := []byte(`{"config_version":1,"default_timeout_ms":60000,"max_timeout_ms":300000,"destination_policy":[{"id":"host-rule","rule_type":"host","action":"deny","enabled":true,"normalized_host":"blocked.example"}]}`)
	var decoded Snapshot
	err = json.Unmarshal(legacyJSON, &decoded)
	if err != nil {
		t.Fatalf("json.Unmarshal(legacy normalized-only snapshot) error = %v", err)
	}
	_, err = PrepareSnapshot(decoded)
	if !errors.Is(err, ErrInvalidSnapshot) {
		t.Fatalf("PrepareSnapshot(legacy normalized-only snapshot) error = %v, want rejected", err)
	}
}

func TestPreparedDestinationRuleUsesSingleNormalizedJSONField(t *testing.T) {
	t.Parallel()

	s := validRuntimeSnapshot()
	s.DestinationRules = []DestinationRule{{
		ID: testDestinationHostRuleID, RuleType: destinationRuleTypeHost, Action: destinationRuleActionDeny, Enabled: true, RawPattern: "Blocked.Example.",
	}}

	prepared, err := PrepareSnapshot(s)
	if err != nil {
		t.Fatalf("PrepareSnapshot() error = %v", err)
	}

	raw, err := json.Marshal(prepared)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var wire struct {
		DestinationRules []map[string]json.RawMessage `json:"destination_policy"`
	}
	err = json.Unmarshal(raw, &wire)
	if err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if len(wire.DestinationRules) != 1 {
		t.Fatalf("destination_policy count = %d, want 1", len(wire.DestinationRules))
	}
	if got := string(wire.DestinationRules[0]["normalized"]); got != `"blocked.example"` {
		t.Fatalf("normalized JSON value = %s, want %q", got, "blocked.example")
	}
	for _, oldField := range []string{"normalized_host", "normalized_cidr", "normalized_ip", "normalized_name"} {
		if _, exists := wire.DestinationRules[0][oldField]; exists {
			t.Errorf("destination_policy still contains legacy field %q", oldField)
		}
	}

	var peerSnapshot Snapshot
	err = json.Unmarshal(raw, &peerSnapshot)
	if err != nil {
		t.Fatalf("peer snapshot unmarshal error = %v", err)
	}
	_, err = PrepareSnapshot(peerSnapshot)
	if err != nil {
		t.Fatalf("PrepareSnapshot(peer snapshot) error = %v", err)
	}
}

func TestPrepareSnapshotRejectsMalformedRuntimePolicyRecords(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*Snapshot){
		"route conditions": func(s *Snapshot) { s.RoutingRules[0].Match.IngressType = "unsupported" },
		"sticky coherence": func(s *Snapshot) { s.RoutingRules[0].AllowStickyFallback = true },
		"pool semantics":   func(s *Snapshot) { s.ExecutorPools[0].AllowedCountries = []string{"AU", "AU"} },
		"destination host": func(s *Snapshot) {
			s.DestinationRules = []DestinationRule{{ID: "d", RuleType: destinationRuleTypeHost, Action: destinationRuleActionDeny, RawPattern: "https://bad.example"}}
		},
		"destination cidr": func(s *Snapshot) {
			s.DestinationRules = []DestinationRule{{ID: "d", RuleType: "cidr", Action: "deny", RawPattern: "not-a-cidr"}}
		},
		"destination metadata": func(s *Snapshot) {
			s.DestinationRules = []DestinationRule{{ID: "d", RuleType: "metadata_ip", Action: "deny", RawPattern: "not-an-ip"}}
		},
		"injection operation": func(s *Snapshot) {
			s.InjectionPolicies = []InjectionPolicy{{ID: "p", Enabled: true, Operations: []InjectionOperation{{Op: "replace", HeaderName: testSnapshotInjectionHeaderName}}}}
		},
		"injection header": func(s *Snapshot) {
			s.InjectionPolicies = []InjectionPolicy{{ID: "p", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: "Bad Header"}}}}
		},
		"injection denied header": func(s *Snapshot) {
			s.InjectionPolicies = []InjectionPolicy{{ID: "p", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: "Content-Length"}}}}
		},
		"injection base64": func(s *Snapshot) {
			s.InjectionPolicies = []InjectionPolicy{{ID: "p", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: testSnapshotInjectionHeaderName, ValueBase64: "!"}}}}
		},
		"injection CRLF": func(s *Snapshot) {
			s.InjectionPolicies = []InjectionPolicy{{ID: "p", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: testSnapshotInjectionHeaderName, ValueBase64: "DQo="}}}}
		},
		"duplicate injection set": func(s *Snapshot) {
			s.InjectionPolicies = []InjectionPolicy{
				{ID: "p1", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: testSnapshotInjectionHeaderName}}},
				{ID: "p2", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: "x-test"}}},
			}
		},
		"fingerprint record": func(s *Snapshot) {
			s.FingerprintProfiles = []FingerprintProfile{{Name: "", Enabled: true}}
		},
		"worker setting": func(s *Snapshot) {
			s.WorkerSettings = []WorkerSetting{{WorkerID: "bad worker", Enabled: true}}
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			s := validRuntimeSnapshot()
			mutate(&s)
			_, err := PrepareSnapshot(s)
			if !errors.Is(err, ErrInvalidSnapshot) {
				t.Fatalf("PrepareSnapshot() error = %v, want ErrInvalidSnapshot", err)
			}
		})
	}
}

func TestPrepareSnapshotStoresIsolatedDecodedInjectionValues(t *testing.T) {
	t.Parallel()

	snapshot := validRuntimeSnapshot()
	snapshot.InjectionPolicies = []InjectionPolicy{{
		ID: "headers", Enabled: true, Operations: []InjectionOperation{{Op: injectionOpSet, HeaderName: testSnapshotInjectionHeaderName, ValueBase64: "dmFsdWU="}},
	}}
	prepared, err := PrepareSnapshot(snapshot)
	if err != nil {
		t.Fatalf("PrepareSnapshot() error = %v", err)
	}

	value := prepared.InjectionPolicies[0].Operations[0].PreparedValue()
	if string(value) != testPreparedInjectionValue {
		t.Fatalf("prepared value = %q, want %q", value, testPreparedInjectionValue)
	}
	value[0] = 'X'
	if got := string(prepared.InjectionPolicies[0].Operations[0].PreparedValue()); got != testPreparedInjectionValue {
		t.Fatalf("mutating returned prepared value changed snapshot to %q", got)
	}

	cloned := prepared.Clone()
	cloned.InjectionPolicies[0].Operations[0].value[0] = 'Y'
	if got := string(prepared.InjectionPolicies[0].Operations[0].PreparedValue()); got != testPreparedInjectionValue {
		t.Fatalf("mutating cloned snapshot changed prepared value to %q", got)
	}
}
