package control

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
type CandidateSource interface {
	CandidatesForPool(poolID string) []PoolCandidate
	RecordFailure(workerID string)
}
