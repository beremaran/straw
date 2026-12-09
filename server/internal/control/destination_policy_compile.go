package control

import (
	"net/netip"
	"sort"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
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
