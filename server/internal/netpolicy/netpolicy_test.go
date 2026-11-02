package netpolicy

import (
	"net/netip"
	"testing"
)

const blockedExample = "blocked.example"

func TestIsMetadataIP(t *testing.T) {
	for _, raw := range []string{"169.254.169.254", "169.254.169.253", "169.254.170.2", "100.100.100.200", "100.100.100.201"} {
		if !IsMetadataIP(netip.MustParseAddr(raw)) {
			t.Errorf("IsMetadataIP(%s) = false, want true", raw)
		}
	}

	if IsMetadataIP(netip.MustParseAddr("169.254.169.252")) {
		t.Error("IsMetadataIP(169.254.169.252) = true, want false")
	}
}

func TestIsInDefaultDeniedPrefix(t *testing.T) {
	for _, raw := range []string{"192.0.2.1", "198.19.0.1", "64:ff9b::1", "::ffff:192.0.2.1"} {
		if !IsInDefaultDeniedPrefix(netip.MustParseAddr(raw)) {
			t.Errorf("IsInDefaultDeniedPrefix(%s) = false, want true", raw)
		}
	}

	if IsInDefaultDeniedPrefix(netip.MustParseAddr("192.0.3.1")) {
		t.Error("IsInDefaultDeniedPrefix(192.0.3.1) = true, want false")
	}
}

func TestHostMatchesSuffix(t *testing.T) {
	tests := []struct {
		host   string
		suffix string
		want   bool
	}{
		{host: blockedExample, suffix: blockedExample, want: true},
		{host: "api." + blockedExample, suffix: blockedExample, want: true},
		{host: "notblocked.example", suffix: blockedExample, want: false},
		{host: blockedExample + ".evil", suffix: blockedExample, want: false},
		{host: blockedExample, suffix: "", want: false},
	}

	for _, test := range tests {
		if got := HostMatchesSuffix(test.host, test.suffix); got != test.want {
			t.Errorf("HostMatchesSuffix(%q, %q) = %t, want %t", test.host, test.suffix, got, test.want)
		}
	}
}
