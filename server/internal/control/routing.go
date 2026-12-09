package control

import (
	"sync"
)

type MatchConditions struct {
	Tags        []string
	Country     string
	Region      string
	IPType      string
	IngressType string
	TargetHost  string
}
type RoutingRule struct {
	ID                      string
	Priority                int
	Enabled                 bool
	Match                   MatchConditions
	TargetPoolID            string
	StickySessionTTLSeconds uint32
	AllowStickyFallback     bool
}
type PoolPolicy struct {
	PoolID                  string
	Enabled                 bool
	ExecutorType            string
	Tags                    []string
	AllowDegradedWorkers    bool
	AllowedCountries        []string
	AllowedRegions          []string
	AllowedIPTypes          []string
	UpstreamProxyID         string
	TrustedRemoteResolution bool
}
type RouteRequest struct {
	Tags            []string
	Country         string
	Region          string
	IPType          string
	IngressType     string
	TargetHost      string
	StickySessionID string

	FingerprintProfile string
}
type RouteOutcome struct {
	OK                      bool
	ErrorCode               ErrorCode
	RuleID                  string
	PoolID                  string
	WorkerID                string
	ExecutorType            string
	SessionID               string
	AssignSubject           string
	Sticky                  bool
	UpstreamProxyID         string
	TrustedRemoteResolution bool
	StickySessionTTLSeconds uint32
	ProtocolMinor           uint32
}
type RuleProvider interface {
	Rules() []RoutingRule
}
type PoolPolicyProvider interface {
	PoolPolicy(poolID string) PoolPolicy
}
type CandidateSource interface {
	CandidatesForPool(poolID string) []PoolCandidate
	RecordFailure(workerID string)
}
type StaticPoolPolicyProvider struct {
	mu       sync.Mutex
	policies map[string]PoolPolicy
}

func NewStaticPoolPolicyProvider(policies []PoolPolicy) *StaticPoolPolicyProvider {
	p := &StaticPoolPolicyProvider{policies: make(map[string]PoolPolicy)}
	for _, pol := range policies {
		p.policies[pol.PoolID] = pol
	}

	return p
}

func (p *StaticPoolPolicyProvider) PoolPolicy(poolID string) PoolPolicy {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.policies[poolID]
}
