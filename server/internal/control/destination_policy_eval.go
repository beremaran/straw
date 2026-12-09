package control

import (
	"net/netip"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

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

func evaluateLiteralIPDeny(addr netip.Addr, deniedCidrs, allowedCidrs []netip.Prefix) *ValidationError {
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

func resolveDestinationMode(upstreamProxyEnabled, upstreamProxyTrusted bool) (strawpb.DestinationResolutionMode, *ValidationError) {
	if !upstreamProxyEnabled {
		return strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL, nil
	}

	if !upstreamProxyTrusted {
		return 0, destinationDeniedError()
	}

	return strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE, nil
}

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
