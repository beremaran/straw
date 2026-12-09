package config

import (
	"errors"
	"testing"
)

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
