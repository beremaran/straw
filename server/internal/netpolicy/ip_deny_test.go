package netpolicy

import (
	"net/netip"
	"testing"
)

func TestIPDenyChainDenied(t *testing.T) {
	legacyLoopback := netip.MustParseAddr("127.0.0.9")
	private := netip.MustParseAddr("10.1.1.1")
	metadata := netip.MustParseAddr("169.254.169.254")
	linkLocal := netip.MustParseAddr("fe80::1")
	multicast := netip.MustParseAddr("224.0.0.1")
	defaultDenied := netip.MustParseAddr("192.0.2.1")
	public := netip.MustParseAddr("203.0.114.9")
	global := netip.MustParseAddr("2001:db8::1")

	prefix := netip.MustParsePrefix("203.0.114.0/24")

	tests := []struct {
		name   string
		addr   netip.Addr
		input  IPDenyChainInput
		want   bool
		detail string
	}{
		{"Is4In6 always denied", netip.MustParseAddr("::ffff:1.2.3.4"), IPDenyChainInput{}, true, "Is4In6 ignored by allow flags"},
		{"allowed CIDR short-circuits", public, IPDenyChainInput{Allowed: []netip.Prefix{prefix}}, false, "allowed override"},
		{"allowed CIDR does not cover", public, IPDenyChainInput{Allowed: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}}, false, "public with no match stays unmatched"},
		{"denied CIDR hit", public, IPDenyChainInput{Denied: []netip.Prefix{prefix}}, true, "denied CIDR"},
		{"metadata denied unallowed", metadata, IPDenyChainInput{}, true, "metadata"},
		{"metadata allowed by flag", metadata, IPDenyChainInput{AllowMetadataIps: true, AllowLinkLocal: true}, false, "link-local suppressed by allow flag"},
		{"loopback denied", legacyLoopback, IPDenyChainInput{}, true, "loopback"},
		{"loopback allowed by flag", legacyLoopback, IPDenyChainInput{AllowLoopback: true}, false, "loopback suppressed"},
		{"link-local denied", linkLocal, IPDenyChainInput{}, true, "link-local"},
		{"link-local allowed by flag", linkLocal, IPDenyChainInput{AllowLinkLocal: true}, false, "link-local suppressed"},
		{"multicast denied", multicast, IPDenyChainInput{}, true, "multicast"},
		{"multicast allowed by flag", multicast, IPDenyChainInput{AllowMulticast: true}, false, "multicast suppressed"},
		{"private denied", private, IPDenyChainInput{}, true, "private"},
		{"private allowed by flag", private, IPDenyChainInput{AllowPrivate: true}, false, "private suppressed"},
		{"default-denied prefix denied", defaultDenied, IPDenyChainInput{}, true, "default-denied prefix"},
		{"public address unmatched", global, IPDenyChainInput{}, false, "public stays unmatched"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := IPDenyChainDenied(test.addr, test.input); got != test.want {
				t.Errorf("IPDenyChainDenied(%v) = %t, want %t (%s)", test.addr, got, test.want, test.detail)
			}
		})
	}
}
