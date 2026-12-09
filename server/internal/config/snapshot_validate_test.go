package config

import (
	"errors"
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
