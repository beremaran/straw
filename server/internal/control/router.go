package control

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/beremaran/straw/server/internal/config"
)

type roundRobinCursor struct {
	mu    sync.Mutex
	index map[string]int
}

func newRoundRobinCursor() *roundRobinCursor {
	return &roundRobinCursor{index: make(map[string]int)}
}

func (c *roundRobinCursor) next(key string, tiedCount int) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	i := c.index[key] % tiedCount
	c.index[key] = i + 1

	return i
}

type Router struct {
	rules      []config.RoutingRule
	policies   map[string]config.ExecutorPool
	candidates CandidateSource
	sticky     StickyBackend
	cursor     *roundRobinCursor
	now        func() time.Time
}
type ruleEvaluation struct {
	outcome           RouteOutcome
	selected          bool
	terminal          bool
	profileRejected   bool
	capacityExhausted bool
}

func NewRouter(rules []config.RoutingRule, policies map[string]config.ExecutorPool, candidates CandidateSource, sticky StickyBackend, cursor *roundRobinCursor, now func() time.Time) *Router {
	if now == nil {
		now = time.Now
	}

	if cursor == nil {
		cursor = newRoundRobinCursor()
	}

	return &Router{
		rules:      rules,
		policies:   policies,
		candidates: candidates,
		sticky:     sticky,
		cursor:     cursor,
		now:        now,
	}
}

func (rt *Router) Evaluate(ctx context.Context, req RouteRequest) RouteOutcome {
	rules := rt.matchingRules(req)
	if len(rules) == 0 {
		return RouteOutcome{ErrorCode: RouteNoMatch}
	}

	profileRejected := false
	capacityRejected := false

	for _, rule := range rules {
		evaluation := rt.evaluateRule(ctx, req, rule)
		if evaluation.terminal || evaluation.selected {
			return evaluation.outcome
		}

		profileRejected = profileRejected || evaluation.profileRejected
		capacityRejected = capacityRejected || evaluation.capacityExhausted
	}

	if profileRejected {
		return RouteOutcome{ErrorCode: UnsupportedFingerprint}
	}

	if capacityRejected {
		return RouteOutcome{ErrorCode: ExecutorCapacityExhausted}
	}

	return RouteOutcome{ErrorCode: RouteUnavailable}
}

func (rt *Router) evaluateRule(ctx context.Context, req RouteRequest, rule config.RoutingRule) ruleEvaluation {
	policy := rt.policies[rule.TargetPoolID]
	ordinary, atCapacity := rt.eligibleCandidates(req, rule, policy)
	candidates := filterFingerprintCandidates(ordinary, req.FingerprintProfile)

	evaluation := ruleEvaluation{capacityExhausted: atCapacity}
	if len(ordinary) > 0 && len(candidates) == 0 && namedFingerprintRequested(req.FingerprintProfile) {
		evaluation.profileRejected = true

		return evaluation
	}

	if req.StickySessionID != "" {
		outcome, handled := rt.evaluateSticky(ctx, req, rule, policy, candidates)
		if handled {
			evaluation.outcome = outcome
			evaluation.terminal = true
			evaluation.selected = outcome.OK

			return evaluation
		}

		return evaluation
	}

	picked, ok := rt.selectExecutor(rule.TargetPoolID, candidates)
	if !ok {
		return evaluation
	}

	evaluation.outcome = successfulRouteOutcome(rule, policy, picked, false)
	evaluation.selected = true

	return evaluation
}

func (rt *Router) selectExecutor(poolID string, candidates []PoolCandidate) (PoolCandidate, bool) {
	if len(candidates) == 0 {
		return PoolCandidate{}, false
	}

	minLoad := load(candidates[0])
	for _, c := range candidates[1:] {
		if l := load(c); l < minLoad {
			minLoad = l
		}
	}

	tied := make([]PoolCandidate, 0, len(candidates))
	for _, c := range candidates {
		if load(c) == minLoad {
			tied = append(tied, c)
		}
	}

	slices.SortStableFunc(tied, func(a, b PoolCandidate) int {
		return cmp.Compare(a.WorkerID, b.WorkerID)
	})

	idx := rt.cursor.next(poolID, len(tied))

	return tied[idx], true
}

func load(c PoolCandidate) float64 {
	if c.MaxConcurrency == 0 {
		return 0
	}

	return float64(c.ActiveRequests) / float64(c.MaxConcurrency)
}
