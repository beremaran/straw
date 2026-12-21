package egress

import (
	"context"
	"net/netip"
	"strings"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/netpolicy"
)

func validateResolvedIP(policy *strawpb.DestinationPolicy, addr netip.Addr) *executionError {
	if policy == nil {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidDestinationFact)
	}

	if addr.Is4In6() {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, dnsDeniedIPFact)
	}

	allowed, err := netpolicy.ParsePrefixes(policy.GetAllowedCidrs())
	if err != nil {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidDestinationFact)
	}

	if netpolicy.ContainsPrefix(allowed, addr) {
		return nil
	}

	denied, err := netpolicy.ParsePrefixes(policy.GetDeniedCidrs())
	if err != nil {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidDestinationFact)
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

func validateHostSuffixPolicy(host string, policy *strawpb.DestinationPolicy) *executionError {
	if netpolicy.MatchesAnySuffix(host, policy.GetDeniedHostSuffixes()) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, hostDeniedSuffixFact)
	}

	return nil
}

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
		if cn != "" && cn != normalizedHost && netpolicy.MatchesAnySuffix(cn, suffixes) {
			return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, cnameDeniedSuffixFact)
		}
	}

	return nil
}
