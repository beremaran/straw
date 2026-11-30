package egress

import (
	"context"
	"net/netip"
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

// validateResolvedIP applies the precedence order Control's resolver promises
// (internal/control/destination_policy.go evaluateLiteralIPDeny):
// Is4In6 (unconditional) -> allowed_cidrs override -> denied_cidrs ->
// metadata/private/loopback/link-local/multicast -> default-deny prefixes.
// allowed_cidrs is a true override: a match short-circuits every later check,
// including denied_cidrs. Is4In6 is never overridable.
// Both call paths share netpolicy.IPDenyChainDenied as the canonical
// implementation (Is4In6 -> allowed -> denied -> metadata/loopback/
// link-local/multicast/private -> default-denied prefixes).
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

	if netpolicy.IPDenyChainDenied(addr, netpolicy.IPDenyChainInput{
		Allowed:          allowed,
		Denied:           denied,
		AllowMetadataIps: policy.GetAllowMetadataIps(),
		AllowLoopback:    policy.GetAllowLoopback(),
		AllowLinkLocal:   policy.GetAllowLinkLocal(),
		AllowMulticast:   policy.GetAllowMulticast(),
		AllowPrivate:     policy.GetAllowPrivateRanges(),
	}) {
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
		if netpolicy.HostMatchesSuffix(host, suffix) {
			return true
		}
	}

	return false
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
