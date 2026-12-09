package config

import (
	"encoding/json"
	"errors"
	"testing"
)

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
