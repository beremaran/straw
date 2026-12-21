package netpolicy

import "net/netip"

func ContainsPrefix(prefixes []netip.Prefix, addr netip.Addr) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}

func ParsePrefixes(raw []string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(raw))
	var firstErr error

	for _, s := range raw {
		prefix, err := netip.ParsePrefix(s)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		prefixes = append(prefixes, prefix)
	}

	return prefixes, firstErr
}
