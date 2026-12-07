package netpolicy

import "net/netip"

type IPDenyChainInput struct {
	Allowed          []netip.Prefix
	Denied           []netip.Prefix
	AllowMetadataIps bool
	AllowLoopback    bool
	AllowLinkLocal   bool
	AllowMulticast   bool
	AllowPrivate     bool
}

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
