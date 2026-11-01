package egress

import (
	"context"
	"net/netip"
	"slices"
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

// validateResolvedIP applies the precedence order Control's resolver promises
// (internal/control/destination_policy.go evaluateLiteralIPDeny):
// Is4In6 (unconditional) -> allowed_cidrs override -> denied_cidrs ->
// metadata/private/loopback/link-local/multicast -> default-deny prefixes.
// allowed_cidrs is a true override: a match short-circuits every later check,
// including denied_cidrs. Is4In6 is never overridable.
func validateResolvedIP(policy *strawpb.DestinationPolicy, addr netip.Addr) *executionError {
	if policy == nil {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidDestinationFact)
	}

	if addr.Is4In6() {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, dnsDeniedIPFact)
	}

	allowed, failure := parsePrefixes(policy.GetAllowedCidrs())
	if failure != nil {
		return failure
	}

	if prefixesContain(allowed, addr) {
		return nil
	}

	denied, failure := parsePrefixes(policy.GetDeniedCidrs())
	if failure != nil {
		return failure
	}

	if prefixesContain(denied, addr) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, dnsDeniedIPFact)
	}

	if deniedByDefault(policy, addr) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, dnsDeniedIPFact)
	}

	return nil
}

// validateHostSuffixPolicy rejects a request whose target host matches a
// denied_host_suffixes entry as an exact match or dot-boundary suffix.
func validateHostSuffixPolicy(host string, policy *strawpb.DestinationPolicy) *executionError {
	if matchesAnySuffix(host, policy.GetDeniedHostSuffixes()) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, hostDeniedSuffixFact)
	}

	return nil
}

// validateCNAMESuffixPolicy rejects a request when a canonical name returned
// by the resolver matches a denied_cname_suffixes entry.
func validateCNAMESuffixPolicy(ctx context.Context, resolver Resolver, host string, policy *strawpb.DestinationPolicy) *executionError {
	suffixes := policy.GetDeniedCnameSuffixes()
	if len(suffixes) == 0 {
		return nil
	}

	cnames, lookupErr := resolver.LookupCNAME(ctx, host)
	if lookupErr != nil {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, cnameLookupFailedFact)
	}

	normalizedHost := strings.TrimSuffix(strings.ToLower(host), ".")
	for _, cname := range cnames {
		cn := strings.TrimSuffix(strings.ToLower(cname), ".")
		if cn != "" && cn != normalizedHost && matchesAnySuffix(cn, suffixes) {
			return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, cnameDeniedSuffixFact)
		}
	}

	return nil
}

func matchesAnySuffix(host string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if hostMatchesSuffix(host, suffix) {
			return true
		}
	}

	return false
}

func hostMatchesSuffix(host, suffix string) bool {
	if suffix == "" {
		return false
	}

	if host == suffix {
		return true
	}

	return strings.HasSuffix(host, "."+suffix)
}

func deniedByDefault(policy *strawpb.DestinationPolicy, addr netip.Addr) bool {
	if blockedUnless(policy.GetAllowMetadataIps(), isMetadataIP(addr)) {
		return true
	}

	if blockedUnless(policy.GetAllowLoopback(), addr.IsLoopback()) {
		return true
	}

	if blockedUnless(policy.GetAllowLinkLocal(), addr.IsLinkLocalUnicast()) {
		return true
	}

	if blockedUnless(policy.GetAllowMulticast(), addr.IsMulticast()) {
		return true
	}

	if blockedUnless(policy.GetAllowPrivateRanges(), addr.IsPrivate()) {
		return true
	}

	return prefixesContain(defaultDeniedPrefixes, addr)
}

func blockedUnless(allowed bool, blocked bool) bool {
	return blocked && !allowed
}

func parsePrefixes(raw []string) ([]netip.Prefix, *executionError) {
	prefixes := make([]netip.Prefix, 0, len(raw))
	for _, s := range raw {
		prefix, err := netip.ParsePrefix(s)
		if err != nil {
			return nil, executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidDestinationFact)
		}

		prefixes = append(prefixes, prefix)
	}

	return prefixes, nil
}

func prefixesContain(prefixes []netip.Prefix, addr netip.Addr) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}

func isMetadataIP(addr netip.Addr) bool {
	return slices.Contains(metadataIPs, addr)
}

var metadataIPs = []netip.Addr{
	netip.MustParseAddr("169.254.169.254"),
	netip.MustParseAddr("169.254.169.253"),
	netip.MustParseAddr("169.254.170.2"),
	netip.MustParseAddr("100.100.100.200"),
	netip.MustParseAddr("100.100.100.201"),
}

var defaultDeniedPrefixes = []netip.Prefix{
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
