package control

import (
	"net/netip"
	"net/url"
	"sort"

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

// This file resolves the static deployment's destination safety policy.
// Egress remains responsible for final resolved-IP validation immediately
// before connect.

const (
	defaultFingerprintProfileName  = "default"
	baselineFingerprintProfileName = "baseline"
)

// DestinationPolicyRequest is the input to ResolveDestinationPolicy. Snapshot
// is captured at request start. TargetURL must already be validated.
type DestinationPolicyRequest struct {
	Snapshot                    config.Snapshot
	compiledPolicy              *compiledDestinationPolicy
	normalizedTargetHost        string
	TargetURL                   *url.URL
	RequestedFingerprintProfile string // empty means baseline transport

	// UpstreamProxyEnabled/UpstreamProxyTrusted describe deployment config;
	// P0 has no upstream-proxy config surface anywhere in this repo, so P0
	// callers always pass UpstreamProxyEnabled=false and always get
	// DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL.
	UpstreamProxyEnabled bool
	UpstreamProxyTrusted bool

	// MaxInjectedHeaderBytes bounds the aggregate injected header name+value
	// bytes (docs/architecture.md "Maximum injected header bytes is bounded by
	// control.transport.max_frame_data_bytes"); callers pass
	// ControlConfig.Transport.MaxFrameDataBytes.
	MaxInjectedHeaderBytes uint64
	injectionOperations    []strawpb.InjectionOperation
}

// DestinationPolicyResult is the resolved bundle RequestStart carries to
// Egress (docs/architecture.md RequestStart fields
// destination_policy, injection_operations, fingerprint_instruction).
type DestinationPolicyResult struct {
	Policy              *strawpb.DestinationPolicy
	InjectionOperations []*strawpb.InjectionOperation
	FingerprintProfile  string
}

// ResolveDestinationPolicy validates the target host against destination rules,
// resolves ordered header-injection operations, validates the fingerprint
// profile, and selects a destination-resolution mode. It returns a
// *ValidationError using the canonical registry codes (invalid_request,
// destination_denied, header_injection_failed, unsupported_fingerprint) on
// rejection; error messages/details never include the raw target URL/host,
// worker IDs, session IDs, or NATS subjects.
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

// normalizeTargetHost lowercases, IDNA-normalizes, and trims the trailing dot
// from the URL host. It reports whether the normalized host is an IP literal.
func normalizeTargetHost(u *url.URL) (string, netip.Addr, bool, *ValidationError) {
	hostname, err := normalizeHostname(u.Hostname())
	if err != nil {
		return "", netip.Addr{}, false, &ValidationError{Code: InvalidRequest, Message: "url host is not a valid hostname"}
	}

	parsed, err := netip.ParseAddr(hostname)
	isLiteralIP := err == nil

	return hostname, parsed, isLiteralIP, nil
}

// compiledDestinationPolicy holds destination-rule data compiled for one cache generation.
type compiledDestinationPolicy struct {
	deniedCIDRs         []string
	allowedCIDRs        []string
	deniedCIDRPrefixes  []netip.Prefix
	allowedCIDRPrefixes []netip.Prefix
	deniedHostSuffixes  []string
	deniedCNAMESuffixes []string
	hostRules           []config.DestinationRule
}

// compileDestinationRules partitions deployment destination rules into the bundle fields
// Egress consumes. cidr/metadata_ip/private_range all compile into the same
// denied/allowed CIDR sets (docs/architecture.md: they differ from "cidr" only in
// admin-facing label, not enforcement). host/host_suffix and cname_suffix
// compile into suffix lists; an allow_override rule for the same normalized
// value cancels the matching deny entry out of the compiled list, since
// Egress's suffix lists (unlike allowed_cidrs) have no separate override
// concept (docs/architecture.md "Egress performs final resolved-IP validation" —
// cname can only be evaluated post-resolution, so cname_suffix rules are
// never evaluated Control-side the way host/host_suffix are in
// evaluateHostRules).
func compileDestinationRules(rules []config.DestinationRule) compiledDestinationPolicy {
	compiled := compiledDestinationPolicy{}

	var deniedCidrs, allowedCidrs []string

	var deniedHostVals, allowedHostVals, deniedCnameVals, allowedCnameVals []string

	for _, r := range rules {
		if !r.Enabled {
			continue
		}

		switch {
		case destinationRuleCIDRTypes[r.RuleType]:
			deniedCidrs, allowedCidrs = compileCIDRRule(r, deniedCidrs, allowedCidrs)
		case destinationRuleHostTypes[r.RuleType]:
			compiled.hostRules = append(compiled.hostRules, r)
			if r.Action == destinationRuleActionAllowOverride {
				allowedHostVals = append(allowedHostVals, r.Normalized)
			} else {
				deniedHostVals = append(deniedHostVals, r.Normalized)
			}
		case r.RuleType == destinationRuleTypeCNAMESuffix:
			if r.Action == destinationRuleActionAllowOverride {
				allowedCnameVals = append(allowedCnameVals, r.Normalized)
			} else {
				deniedCnameVals = append(deniedCnameVals, r.Normalized)
			}
		}
	}

	compiled.deniedHostSuffixes = subtractOverrides(deniedHostVals, allowedHostVals)
	compiled.deniedCNAMESuffixes = subtractOverrides(deniedCnameVals, allowedCnameVals)

	sort.Strings(deniedCidrs)
	sort.Strings(allowedCidrs)
	sort.Strings(compiled.deniedHostSuffixes)
	sort.Strings(compiled.deniedCNAMESuffixes)

	compiled.deniedCIDRs = deniedCidrs
	compiled.allowedCIDRs = allowedCidrs
	compiled.deniedCIDRPrefixes = parseCIDRs(deniedCidrs)
	compiled.allowedCIDRPrefixes = parseCIDRs(allowedCidrs)

	return compiled
}

// subtractOverrides removes any denied value also present in allowed,
// implementing allow_override precedence for the flat suffix lists Egress
// enforces (no per-request evaluation available for host_suffix/cname_suffix
// there, unlike allowed_cidrs).
func subtractOverrides(denied, allowed []string) []string {
	if len(allowed) == 0 {
		return denied
	}

	allowedSet := make(map[string]bool, len(allowed))
	for _, v := range allowed {
		allowedSet[v] = true
	}

	out := make([]string, 0, len(denied))

	for _, v := range denied {
		if !allowedSet[v] {
			out = append(out, v)
		}
	}

	return out
}

func compileCIDRRule(r config.DestinationRule, deniedCidrs, allowedCidrs []string) ([]string, []string) {
	value := r.Normalized
	if value == "" {
		return deniedCidrs, allowedCidrs
	}

	if r.RuleType == destinationRuleTypeIP {
		addr, err := netip.ParseAddr(value)
		if err != nil {
			return deniedCidrs, allowedCidrs
		}

		value = netip.PrefixFrom(addr, addr.BitLen()).String()
	}

	if r.Action == destinationRuleActionAllowOverride {
		return deniedCidrs, append(allowedCidrs, value)
	}

	return append(deniedCidrs, value), allowedCidrs
}

// evaluateHostRules rejects the request when the host matches an enabled
// host/host_suffix rule with a deny action and no matching enabled
// allow_override rule (docs/architecture.md "Destination Deny Normalization").
// host matches exactly;
// host_suffix additionally matches subdomains through the shared netpolicy
// suffix predicate.
func evaluateHostRules(host string, rules []config.DestinationRule) *ValidationError {
	denied := false
	allowed := false

	for _, r := range rules {
		if !r.Enabled || !destinationRuleHostTypes[r.RuleType] || !hostMatchesRule(host, r) {
			continue
		}

		if r.Action == destinationRuleActionAllowOverride {
			allowed = true
		} else {
			denied = true
		}
	}

	if denied && !allowed {
		return destinationDeniedError()
	}

	return nil
}

func hostMatchesRule(host string, r config.DestinationRule) bool {
	if r.RuleType == destinationRuleTypeHostSuffix {
		return netpolicy.HostMatchesSuffix(host, r.Normalized)
	}

	return host == r.Normalized
}

// evaluateLiteralIPDeny is Control's fail-fast pre-dispatch check for
// IP-literal targets: private/link-local/multicast/metadata/default-denied
// ranges are denied unless an explicit allowed CIDR covers the address. This
// is a pre-dispatch optimization only — Egress still
// performs the authoritative resolved-IP check after DNS resolution
// (docs/architecture.md "Dial target invariant"). internal/egress/executor.go's
// validateResolvedIP (task 26) checks AllowedCidrs first, before denied_cidrs
// or any default-deny predicate, matching this override precedence exactly.
// Both paths share netpolicy.IPDenyChainDenied as the canonical implementation
// (Is4In6 -> allowed -> denied -> metadata/loopback/link-local/multicast/
// private -> default-denied prefixes).
func evaluateLiteralIPDeny(addr netip.Addr, deniedCidrs, allowedCidrs []netip.Prefix) *ValidationError {
	// Control's fail-fast path is unconditional: it denies metadata/loopback/
	// link-local/multicast/private ranges unless an allowed CIDR covered the
	// address (the allowed short-circuit inside the canonical chain already
	// handles that case).
	if netpolicy.IPDenyChainDenied(addr, netpolicy.IPDenyChainInput{
		Allowed: allowedCidrs,
		Denied:  deniedCidrs,
	}) {
		return destinationDeniedError()
	}

	return nil
}

func parseCIDRs(raw []string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(raw))

	for _, s := range raw {
		prefix, err := netip.ParsePrefix(s)
		if err != nil {
			continue
		}

		prefixes = append(prefixes, prefix)
	}

	return prefixes
}

func destinationDeniedError() *ValidationError {
	return &ValidationError{Code: DestinationDenied, Message: ErrorRegistry[DestinationDenied].Message}
}

// resolveDestinationMode selects DIRECT_LOCAL or UPSTREAM_PROXY_REMOTE per
// deployment config (docs/architecture.md "SSRF Enforcement by Resolution Mode").
// Untrusted upstream-proxy remote resolution is rejected before dispatch.
func resolveDestinationMode(upstreamProxyEnabled, upstreamProxyTrusted bool) (strawpb.DestinationResolutionMode, *ValidationError) {
	if !upstreamProxyEnabled {
		return strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL, nil
	}

	if !upstreamProxyTrusted {
		return 0, destinationDeniedError()
	}

	return strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE, nil
}

// resolveFingerprintProfile validates the requested (or deployment-default)
// fingerprint profile against the snapshot's enabled catalog entries. Worker
// capability is deliberately not consulted here: routing must first compute
// the ordinary route/session candidate set and then apply the exact
// capability filter so route, sticky, and capacity errors retain precedence.
func resolveFingerprintProfile(profiles []config.FingerprintProfile, requested string) (string, *ValidationError) {
	name := requested
	if name == "" {
		name = defaultFingerprintProfileName
	}

	if name == defaultFingerprintProfileName {
		return baselineFingerprintProfileName, nil
	}

	for _, p := range profiles {
		if p.Name == name && p.Enabled {
			return name, nil
		}
	}

	return "", &ValidationError{Code: UnsupportedFingerprint, Message: ErrorRegistry[UnsupportedFingerprint].Message}
}

// resolveInjectionOperations copies prepared operations into a request-owned result.
func resolveInjectionOperations(operations []strawpb.InjectionOperation, maxBytes uint64) ([]*strawpb.InjectionOperation, *ValidationError) {
	out := make([]*strawpb.InjectionOperation, 0, len(operations))

	var totalBytes uint64

	for i := range operations {
		operation := &operations[i]

		totalBytes += uint64(len(operation.HeaderName) + len(operation.Value))
		if maxBytes > 0 && totalBytes > maxBytes {
			return nil, &ValidationError{Code: HeaderInjectionFailed, Message: "injected header bytes exceed configured maximum"}
		}

		out = append(out, &strawpb.InjectionOperation{
			Op:         operation.Op,
			HeaderName: operation.HeaderName,
			Value:      append([]byte(nil), operation.Value...),
		})
	}

	return out, nil
}

func injectionOperationType(op string) strawpb.InjectionOperationType {
	switch op {
	case injectionOpSet:
		return strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_SET
	case injectionOpAppend:
		return strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_APPEND
	case injectionOpRemove:
		return strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_REMOVE
	default:
		return strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_UNSPECIFIED
	}
}
