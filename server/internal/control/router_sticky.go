package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/beremaran/straw/server/internal/config"
)

func (rt *Router) evaluateSticky(ctx context.Context, req RouteRequest, rule config.RoutingRule, policy config.ExecutorPool, candidates []PoolCandidate) (RouteOutcome, bool) {
	pinned, ok, err := rt.sticky.Get(ctx, req.StickySessionID)
	if err != nil {
		return RouteOutcome{ErrorCode: RouteUnavailable}, true
	}

	if ok {
		for _, c := range candidates {
			if c.WorkerID == pinned {
				err = rt.sticky.Set(ctx, req.StickySessionID, pinned, stickyTTL(rule))
				if err != nil {
					return RouteOutcome{ErrorCode: RouteUnavailable}, true
				}

				return successfulRouteOutcome(rule, policy, c, true), true
			}
		}

		if !rule.AllowStickyFallback {
			return RouteOutcome{ErrorCode: StickySessionUnavailable}, true
		}

	}

	picked, ok := rt.selectExecutor(rule.TargetPoolID, candidates)
	if !ok {
		return RouteOutcome{}, false
	}

	err = rt.sticky.Set(ctx, req.StickySessionID, picked.WorkerID, stickyTTL(rule))
	if err != nil {
		return RouteOutcome{ErrorCode: RouteUnavailable}, true
	}

	return successfulRouteOutcome(rule, policy, picked, true), true
}

func successfulRouteOutcome(rule config.RoutingRule, policy config.ExecutorPool, candidate PoolCandidate, sticky bool) RouteOutcome {
	proxyID, trusted := upstreamProxy(policy)
	return RouteOutcome{
		OK: true, RuleID: rule.ID, PoolID: rule.TargetPoolID,
		WorkerID: candidate.WorkerID, ExecutorType: candidate.ExecutorType,
		SessionID: candidate.SessionID, AssignSubject: candidate.AssignSubject, Sticky: sticky,
		UpstreamProxyID: proxyID, TrustedRemoteResolution: trusted,
		StickySessionTTLSeconds: rule.StickySessionTTLSeconds, ProtocolMinor: candidate.ProtocolMinor,
	}
}

func stickyTTL(rule config.RoutingRule) time.Duration {
	return time.Duration(rule.StickySessionTTLSeconds) * time.Second
}

func deriveProviderSessionID(route RouteOutcome, country, region, ipType, stickyID string) string {
	if stickyID == "" || route.StickySessionTTLSeconds == 0 || route.UpstreamProxyID == "" {
		return ""
	}

	input := strings.Join([]string{
		"straw-provider-session-v1", config.DefaultDeploymentID, route.PoolID, route.UpstreamProxyID,
		country, region, ipType, stickyID,
	}, "\x00")
	sum := sha256.Sum256([]byte(input))

	return hex.EncodeToString(sum[:16])
}
