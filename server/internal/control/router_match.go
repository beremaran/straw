package control

import (
	"cmp"
	"slices"

	"github.com/beremaran/straw/server/internal/config"
)

func namedFingerprintRequested(profile string) bool {
	return profile != "" && profile != defaultFingerprintProfileName
}

func filterFingerprintCandidates(candidates []PoolCandidate, requested string) []PoolCandidate {
	if !namedFingerprintRequested(requested) {
		return candidates
	}

	out := make([]PoolCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if slices.Contains(candidate.SupportedFingerprintProfiles, requested) {
			out = append(out, candidate)
		}
	}

	return out
}

func (rt *Router) matchingRules(req RouteRequest) []config.RoutingRule {
	out := make([]config.RoutingRule, 0, len(rt.rules))
	for _, r := range rt.rules {
		if !r.Enabled {
			continue
		}

		if !matches(r.Match, req) {
			continue
		}

		out = append(out, r)
	}

	slices.SortStableFunc(out, func(a, b config.RoutingRule) int {
		return cmp.Compare(a.Priority, b.Priority)
	})

	return out
}

func matches(m config.MatchConditions, req RouteRequest) bool {
	return allTrue([]bool{
		matchesTags(m.Tags, req.Tags),
		matchesCountry(m.Country, req.Country),
		matchesField(m.Region, req.Region),
		matchesField(m.IPType, req.IPType),
		matchesField(m.IngressType, req.IngressType),
		matchesHost(m.TargetHost, req.TargetHost),
	})
}

func matchesField(want, got string) bool {
	return want == "" || (got != "" && want == got)
}

func matchesTags(want, got []string) bool {
	return len(want) == 0 || subset(want, got)
}

func matchesHost(pattern, host string) bool {
	return pattern == "" || (host != "" && hostMatches(pattern, host))
}

func allTrue(checks []bool) bool {
	for _, c := range checks {
		if !c {
			return false
		}
	}

	return true
}

func hostMatches(pattern, host string) bool {
	if len(pattern) > 2 && pattern[:2] == "*." {
		suffix := pattern[1:]

		return len(host) > len(suffix) && host[len(host)-len(suffix):] == suffix
	}

	return pattern == host
}

func (rt *Router) eligibleCandidates(req RouteRequest, rule config.RoutingRule, policy config.ExecutorPool) ([]PoolCandidate, bool) {
	if policy.ID != "" && !policy.Enabled {
		return nil, false
	}

	all := rt.candidates.CandidatesForPool(rule.TargetPoolID)

	out := make([]PoolCandidate, 0, len(all))
	capacityEligible := 0

	for _, c := range all {
		if c.Degraded && !policy.AllowDegradedWorkers {
			continue
		}

		if !capabilitySatisfies(c, req) {
			continue
		}

		if !poolAllows(c, policy) {
			continue
		}

		capacityEligible++

		if c.AvailableCap == 0 {
			continue
		}

		out = append(out, c)
	}

	return out, capacityEligible > 0 && len(out) == 0
}

func capabilitySatisfies(c PoolCandidate, req RouteRequest) bool {
	checks := []bool{
		len(req.Tags) == 0 || subset(req.Tags, c.Tags),
		req.Country == "" || (len(c.Countries) > 0 && containsFold(c.Countries, req.Country)),
		req.Region == "" || (len(c.Regions) > 0 && slices.Contains(c.Regions, req.Region)),
		req.IPType == "" || (len(c.IPTypes) > 0 && slices.Contains(c.IPTypes, req.IPType)),
		req.IngressType == "" || (len(c.IngressModes) > 0 && slices.Contains(c.IngressModes, req.IngressType)),
	}

	return allTrue(checks)
}

func poolAllows(c PoolCandidate, policy config.ExecutorPool) bool {
	if policy.ID != "" && !poolClaimsAllowed(c, policy) {
		return false
	}

	checks := []bool{
		len(policy.AllowedCountries) == 0 || subsetFold(c.Countries, policy.AllowedCountries),
		len(policy.AllowedRegions) == 0 || subset(c.Regions, policy.AllowedRegions),
		len(policy.AllowedIPTypes) == 0 || subset(c.IPTypes, policy.AllowedIPTypes),
	}

	return allTrue(checks)
}

func poolClaimsAllowed(c PoolCandidate, policy config.ExecutorPool) bool {
	if policy.ExecutorType != "" && c.ExecutorType != policy.ExecutorType {
		return false
	}

	proxyID, _ := upstreamProxy(policy)
	if c.UpstreamProxyID != proxyID {
		return false
	}

	if proxyID != "" && c.ProtocolMinor < upstreamProxyProtocolMinor {
		return false
	}

	return subset(policy.Tags, c.Tags)
}

func upstreamProxy(pool config.ExecutorPool) (string, bool) {
	if pool.UpstreamProxy == nil {
		return "", false
	}

	return pool.UpstreamProxy.ID, pool.UpstreamProxy.TrustedRemoteResolution
}
