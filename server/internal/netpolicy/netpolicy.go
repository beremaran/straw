// Package netpolicy defines shared destination policy predicates for network addresses and request headers.
package netpolicy

import "net/netip"

var metadataIPs = [...]netip.Addr{
	netip.MustParseAddr("169.254.169.254"),
	netip.MustParseAddr("169.254.169.253"),
	netip.MustParseAddr("169.254.170.2"),
	netip.MustParseAddr("100.100.100.200"),
	netip.MustParseAddr("100.100.100.201"),
}

var defaultDeniedPrefixes = [...]netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("255.255.255.255/32"),
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("::ffff:0:0/96"),
}

// IsMetadataIP reports whether addr is a recognized cloud metadata address.
func IsMetadataIP(addr netip.Addr) bool {
	for _, metadataIP := range metadataIPs {
		if addr == metadataIP {
			return true
		}
	}

	return false
}

// IsInDefaultDeniedPrefix reports whether addr is in a default-denied prefix.
func IsInDefaultDeniedPrefix(addr netip.Addr) bool {
	for _, prefix := range defaultDeniedPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}

// HostMatchesSuffix reports whether host equals suffix or is below it at a label boundary.
func HostMatchesSuffix(host, suffix string) bool {
	if suffix == "" {
		return false
	}

	if host == suffix {
		return true
	}

	if len(host) <= len(suffix) {
		return false
	}

	return host[len(host)-len(suffix)-1] == '.' && host[len(host)-len(suffix):] == suffix
}
