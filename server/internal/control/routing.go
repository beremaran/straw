package control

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
