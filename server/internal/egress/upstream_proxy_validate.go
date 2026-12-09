package egress

import (
	"net"
	"net/netip"
	"strconv"
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

func validateUpstreamProxyBinding(start *strawpb.RequestStart, profiles map[string]upstreamproxy.Profile, pools map[string]string) (string, *executionError) {
	if start == nil || start.GetDestinationPolicy() == nil {
		return "", nil
	}

	mode := start.GetDestinationPolicy().GetResolutionMode()
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL && mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return "", nil
	}

	boundID, bound := pools[start.GetSelectedPoolId()]

	instruction := start.GetUpstreamProxy()
	if bound {
		return validateBoundUpstreamProxy(mode, boundID, instruction, profiles)
	}

	return validateUnboundUpstreamProxy(mode, instruction)
}

func validateBoundUpstreamProxy(mode strawpb.DestinationResolutionMode, boundID string, instruction *strawpb.UpstreamProxyInstruction, profiles map[string]upstreamproxy.Profile) (string, *executionError) {
	profile, profileExists := profiles[boundID]
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE || instruction == nil || instruction.GetUpstreamProxyId() != boundID || !profileExists || profile.ID() != boundID {
		return boundID, upstreamProxyInstructionFailure()
	}

	return boundID, nil
}

func validateUnboundUpstreamProxy(mode strawpb.DestinationResolutionMode, instruction *strawpb.UpstreamProxyInstruction) (string, *executionError) {
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL || instruction != nil {
		return instruction.GetUpstreamProxyId(), upstreamProxyInstructionFailure()
	}

	return "", nil
}

func validateRemoteLiteralTarget(start *strawpb.RequestStart, target target) *executionError {
	if start.GetDestinationPolicy().GetResolutionMode() != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return nil
	}

	addr, literal := parseLiteralTarget(target.host)
	if !literal {
		return nil
	}

	return validateResolvedIP(start.GetDestinationPolicy(), addr)
}

func parseLiteralTarget(host string) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(host)

	return addr, err == nil
}

func proxyDialTargetMatches(address string, target target) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}

	return strings.TrimSuffix(strings.ToLower(host), ".") == target.host && port == strconv.FormatUint(uint64(target.port), 10)
}
