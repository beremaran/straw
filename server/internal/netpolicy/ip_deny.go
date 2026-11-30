package netpolicy

import "net/netip"

// IPDenyChainInput carries the compiled inputs to the resolved-IP deny
// precedence chain shared by the Control and Egress call paths.
type IPDenyChainInput struct {
	Allowed          []netip.Prefix
	Denied           []netip.Prefix
	AllowMetadataIps bool
	AllowLoopback    bool
	AllowLinkLocal   bool
	AllowMulticast   bool
	AllowPrivate     bool
}

// IPDenyChainDenied implements the canonical resolved-IP deny precedence
// chain: Is4In6 (unconditional) -> allowed_cidrs (override) -> denied_cidrs ->
// metadata/loopback/link-local/multicast/private (respecting the allow
// flags) -> default-denied prefixes. A match in Allowed short-circuits every
// later check, including denied_cidrs. Is4In6 is never overridable.
func IPDenyChainDenied(addr netip.Addr, input IPDenyChainInput) bool {
	if addr.Is4In6() {
		return true
	}

	if containsAnyPrefix(input.Allowed, addr) {
		return false
	}

	if containsAnyPrefix(input.Denied, addr) {
		return true
	}

	if IsMetadataIP(addr) && !input.AllowMetadataIps {
		return true
	}

	if addr.IsLoopback() && !input.AllowLoopback {
		return true
	}

	if addr.IsLinkLocalUnicast() && !input.AllowLinkLocal {
		return true
	}

	if addr.IsMulticast() && !input.AllowMulticast {
		return true
	}

	if addr.IsPrivate() && !input.AllowPrivate {
		return true
	}

	return IsInDefaultDeniedPrefix(addr)
}

func containsAnyPrefix(prefixes []netip.Prefix, addr netip.Addr) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}
