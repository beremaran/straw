package control

import (
	"sort"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

type dispatchResult struct {
	status                     uint32
	headers                    []*strawpb.Header
	body                       []byte
	size                       uint64
	egressMs                   int64
	selectedFingerprintProfile string
	executedFingerprintProfile string
	responseUpload             *receipt.ResponseUpload
	responseReceiptID          string
	responseReceiptSHA256      string
}

type cachedSnapshot struct {
	config              config.Snapshot
	routingRules        []RoutingRule
	poolPolicies        map[string]PoolPolicy
	deny                compiledDenyPolicy
	injectionOperations []strawpb.InjectionOperation
}

func prepareCachedSnapshot(snapshot config.Snapshot) *cachedSnapshot {
	cloned := snapshot.Clone()
	prepared := &cachedSnapshot{
		config:              cloned,
		routingRules:        make([]RoutingRule, 0, len(cloned.RoutingRules)),
		poolPolicies:        make(map[string]PoolPolicy, len(cloned.ExecutorPools)),
		deny:                compileDenyRules(cloned.DenyRules),
		injectionOperations: prepareCachedInjectionOperations(cloned.InjectionPolicies),
	}

	for _, rule := range cloned.RoutingRules {
		prepared.routingRules = append(prepared.routingRules, RoutingRule{
			ID:                      rule.ID,
			Priority:                rule.Priority,
			Enabled:                 rule.Enabled,
			Match:                   matchFromSnapshot(rule.Match),
			TargetPoolID:            rule.TargetPoolID,
			StickySessionTTLSeconds: rule.StickySessionTTLSeconds,
			AllowStickyFallback:     rule.AllowStickyFallback,
		})
	}

	for _, policy := range poolPoliciesFromSnapshot("", cloned.ExecutorPools) {
		prepared.poolPolicies[policy.PoolID] = policy
	}

	return prepared
}

func prepareCachedInjectionOperations(policies []config.InjectionPolicy) []strawpb.InjectionOperation {
	sorted := append([]config.InjectionPolicy(nil), policies...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	var operations []strawpb.InjectionOperation

	for _, policy := range sorted {
		if !policy.Enabled {
			continue
		}

		for _, operation := range policy.Operations {
			operations = append(operations, strawpb.InjectionOperation{
				Op:         injectionOperationType(operation.Op),
				HeaderName: operation.HeaderName,
				Value:      operation.PreparedValue(),
			})
		}
	}

	return operations
}

func (s *cachedSnapshot) RulesForDeployment(string) []RoutingRule {
	return s.routingRules
}

func (s *cachedSnapshot) PoolPolicy(deploymentID, poolID string) PoolPolicy {
	policy := s.poolPolicies[poolID]
	policy.DeploymentID = deploymentID

	return policy
}

func (s *cachedSnapshot) immutableRules() []RoutingRule {
	return s.routingRules
}

func matchFromSnapshot(m config.MatchConditions) MatchConditions {
	return MatchConditions{
		Tags:        append([]string(nil), m.Tags...),
		Country:     m.Country,
		Region:      m.Region,
		IPType:      m.IPType,
		IngressType: m.IngressType,
		TargetHost:  m.TargetHost,
	}
}
