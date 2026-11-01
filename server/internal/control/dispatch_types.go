package control

import (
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
	config       config.Snapshot
	routingRules []RoutingRule
	poolPolicies map[string]PoolPolicy
	deny         compiledDenyPolicy
}

func prepareCachedSnapshot(snapshot config.Snapshot) *cachedSnapshot {
	cloned := snapshot.Clone()
	prepared := &cachedSnapshot{
		config:       cloned,
		routingRules: make([]RoutingRule, 0, len(cloned.RoutingRules)),
		poolPolicies: make(map[string]PoolPolicy, len(cloned.ExecutorPools)),
		deny:         compileDenyRules(cloned.DenyRules),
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
