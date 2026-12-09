package control

import (
	"net/netip"
	"net/url"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

const (
	destinationRuleTypeHost            = "host"
	destinationRuleTypeHostSuffix      = "host_suffix"
	destinationRuleTypeCIDR            = "cidr"
	destinationRuleTypeIP              = "ip"
	destinationRuleTypeCNAMESuffix     = "cname_suffix"
	destinationRuleTypeMetadataIP      = "metadata_ip"
	destinationRuleTypePrivateRange    = "private_range"
	destinationRuleActionDeny          = "deny"
	destinationRuleActionAllowOverride = "allow_override"
	injectionOpSet                     = "set"
	injectionOpAppend                  = "append"
	injectionOpRemove                  = "remove"
)

var (
	destinationRuleCIDRTypes = map[string]bool{destinationRuleTypeCIDR: true, destinationRuleTypeIP: true, destinationRuleTypeMetadataIP: true, destinationRuleTypePrivateRange: true}
	destinationRuleHostTypes = map[string]bool{destinationRuleTypeHost: true, destinationRuleTypeHostSuffix: true}
)

const (
	defaultFingerprintProfileName  = "default"
	baselineFingerprintProfileName = "baseline"
)

type DestinationPolicyRequest struct {
	Snapshot                    config.Snapshot
	compiledPolicy              *compiledDestinationPolicy
	normalizedTargetHost        string
	TargetURL                   *url.URL
	RequestedFingerprintProfile string

	UpstreamProxyEnabled bool
	UpstreamProxyTrusted bool

	MaxInjectedHeaderBytes uint64
	injectionOperations    []strawpb.InjectionOperation
}
type DestinationPolicyResult struct {
	Policy              *strawpb.DestinationPolicy
	InjectionOperations []*strawpb.InjectionOperation
	FingerprintProfile  string
}

func ResolveDestinationPolicy(req DestinationPolicyRequest) (*DestinationPolicyResult, *ValidationError) {
	if req.TargetURL == nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "target url is required"}
	}

	host, addr, isLiteralIP, verr := destinationRequestHost(req)
	if verr != nil {
		return nil, verr
	}

	compiled := destinationPolicyForRequest(req)

	verr = evaluateHostRules(host, compiled.hostRules)
	if verr != nil {
		return nil, verr
	}

	if isLiteralIP {
		verr = evaluateLiteralIPDeny(addr, compiled.deniedCIDRPrefixes, compiled.allowedCIDRPrefixes)
		if verr != nil {
			return nil, verr
		}
	}

	resolutionMode, verr := resolveDestinationMode(req.UpstreamProxyEnabled, req.UpstreamProxyTrusted)
	if verr != nil {
		return nil, verr
	}

	fingerprint, verr := resolveFingerprintProfile(req.Snapshot.FingerprintProfiles, req.RequestedFingerprintProfile)
	if verr != nil {
		return nil, verr
	}

	ops, verr := resolveInjectionOperations(req.injectionOperations, req.MaxInjectedHeaderBytes)
	if verr != nil {
		return nil, verr
	}

	policy := &strawpb.DestinationPolicy{
		AllowLoopback:       allowedPrefixesContain(compiled.allowedCIDRPrefixes, func(addr netip.Addr) bool { return addr.IsLoopback() }),
		AllowPrivateRanges:  allowedPrefixesContain(compiled.allowedCIDRPrefixes, func(addr netip.Addr) bool { return addr.IsPrivate() }),
		AllowLinkLocal:      allowedPrefixesContain(compiled.allowedCIDRPrefixes, func(addr netip.Addr) bool { return addr.IsLinkLocalUnicast() }),
		AllowMulticast:      allowedPrefixesContain(compiled.allowedCIDRPrefixes, func(addr netip.Addr) bool { return addr.IsMulticast() }),
		AllowMetadataIps:    allowedPrefixesContain(compiled.allowedCIDRPrefixes, netpolicy.IsMetadataIP),
		DeniedCidrs:         append([]string(nil), compiled.deniedCIDRs...),
		AllowedCidrs:        append([]string(nil), compiled.allowedCIDRs...),
		DeniedHostSuffixes:  append([]string(nil), compiled.deniedHostSuffixes...),
		DeniedCnameSuffixes: append([]string(nil), compiled.deniedCNAMESuffixes...),
		ResolutionMode:      resolutionMode,
	}

	return &DestinationPolicyResult{Policy: policy, InjectionOperations: ops, FingerprintProfile: fingerprint}, nil
}

func destinationRequestHost(req DestinationPolicyRequest) (string, netip.Addr, bool, *ValidationError) {
	if req.normalizedTargetHost == "" {
		return normalizeTargetHost(req.TargetURL)
	}

	addr, err := netip.ParseAddr(req.normalizedTargetHost)

	return req.normalizedTargetHost, addr, err == nil, nil
}

func destinationPolicyForRequest(req DestinationPolicyRequest) *compiledDestinationPolicy {
	if req.compiledPolicy != nil {
		return req.compiledPolicy
	}

	prepared := compileDestinationRules(req.Snapshot.DestinationRules)

	return &prepared
}

func allowedPrefixesContain(prefixes []netip.Prefix, match func(netip.Addr) bool) bool {
	for _, prefix := range prefixes {
		if match(prefix.Addr()) {
			return true
		}
	}

	return false
}

func normalizeTargetHost(u *url.URL) (string, netip.Addr, bool, *ValidationError) {
	hostname, err := normalizeHostname(u.Hostname())
	if err != nil {
		return "", netip.Addr{}, false, &ValidationError{Code: InvalidRequest, Message: "url host is not a valid hostname"}
	}

	parsed, err := netip.ParseAddr(hostname)
	isLiteralIP := err == nil

	return hostname, parsed, isLiteralIP, nil
}
