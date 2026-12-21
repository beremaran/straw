package control

import (
	"fmt"
	"net/netip"
	"sort"

	"github.com/beremaran/straw/server/internal/config"
)

type compiledDestinationPolicy struct {
	deniedCIDRs         []string
	allowedCIDRs        []string
	deniedCIDRPrefixes  []netip.Prefix
	allowedCIDRPrefixes []netip.Prefix
	deniedHostSuffixes  []string
	deniedCNAMESuffixes []string
	hostRules           []config.DestinationRule
}

func compileDestinationRules(rules []config.DestinationRule) (compiledDestinationPolicy, error) {
	compiled := compiledDestinationPolicy{}

	var deniedCidrs, allowedCidrs []string

	var deniedHostVals, allowedHostVals, deniedCnameVals, allowedCnameVals []string

	for _, r := range rules {
		if !r.Enabled {
			continue
		}

		switch {
		case destinationRuleCIDRTypes[r.RuleType]:
			var err error
			deniedCidrs, allowedCidrs, err = compileCIDRRule(r, deniedCidrs, allowedCidrs)
			if err != nil {
				return compiledDestinationPolicy{}, err
			}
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

	deniedPrefixes, err := parseCIDRs(deniedCidrs)
	if err != nil {
		return compiledDestinationPolicy{}, err
	}

	allowedPrefixes, err := parseCIDRs(allowedCidrs)
	if err != nil {
		return compiledDestinationPolicy{}, err
	}

	compiled.deniedCIDRPrefixes = deniedPrefixes
	compiled.allowedCIDRPrefixes = allowedPrefixes

	return compiled, nil
}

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

func compileCIDRRule(r config.DestinationRule, deniedCidrs, allowedCidrs []string) ([]string, []string, error) {
	value := r.Normalized
	if value == "" {
		return deniedCidrs, allowedCidrs, fmt.Errorf("destination rule %q: normalized value is empty", r.ID)
	}

	if r.RuleType == destinationRuleTypeIP || r.RuleType == destinationRuleTypeMetadataIP {
		addr, err := netip.ParseAddr(value)
		if err != nil {
			return deniedCidrs, allowedCidrs, fmt.Errorf("destination rule %q: %w", r.ID, err)
		}

		value = netip.PrefixFrom(addr, addr.BitLen()).String()
	} else if _, err := netip.ParsePrefix(value); err != nil {
		return deniedCidrs, allowedCidrs, fmt.Errorf("destination rule %q: %w", r.ID, err)
	}

	if r.Action == destinationRuleActionAllowOverride {
		return deniedCidrs, append(allowedCidrs, value), nil
	}

	return append(deniedCidrs, value), allowedCidrs, nil
}
