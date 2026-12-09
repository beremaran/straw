package control

import (
	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func deploymentPools(refs []*strawpb.RegisterRequest_PoolRef, configured map[string]config.ExecutorPool, protocolMinor uint32) ([]AllowedPool, string) {
	if len(refs) == 0 {
		refs = []*strawpb.RegisterRequest_PoolRef{{DeploymentId: config.DefaultDeploymentID, PoolId: config.DefaultPoolID}}
	}

	pools := make([]AllowedPool, 0, len(refs))
	seen := make(map[string]struct{}, len(refs))

	for _, ref := range refs {
		poolID, ok := deploymentPoolID(ref)
		if !ok {
			return nil, rejectInvalidPool
		}

		if _, duplicate := seen[poolID]; duplicate {
			return nil, rejectInvalidPool
		}

		allowed, reason := allowedDeploymentPool(ref, poolID, configured, protocolMinor)
		if reason != "" {
			return nil, reason
		}

		seen[poolID] = struct{}{}

		pools = append(pools, allowed)
	}

	return pools, ""
}

func deploymentPoolID(ref *strawpb.RegisterRequest_PoolRef) (string, bool) {
	if ref == nil {
		return "", false
	}

	if deploymentID := ref.GetDeploymentId(); deploymentID != "" && deploymentID != config.DefaultDeploymentID {
		return "", false
	}

	poolID := ref.GetPoolId()
	if poolID == "" {
		poolID = config.DefaultPoolID
	}

	return poolID, true
}

func allowedDeploymentPool(ref *strawpb.RegisterRequest_PoolRef, poolID string, configured map[string]config.ExecutorPool, protocolMinor uint32) (AllowedPool, string) {
	pool, ok := configured[poolID]
	if !ok {
		return AllowedPool{}, rejectInvalidPool
	}

	upstreamProxyID := ref.GetUpstreamProxyId()
	if upstreamProxyID != "" && protocolMinor < upstreamProxyProtocolMinor {
		return AllowedPool{}, rejectIncompatibleProto
	}

	if upstreamProxyID != configuredUpstreamProxyID(pool) {
		return AllowedPool{}, rejectInvalidPool
	}

	return AllowedPool{PoolID: poolID, UpstreamProxyID: upstreamProxyID}, ""
}

func configuredUpstreamProxyID(pool config.ExecutorPool) string {
	if pool.UpstreamProxy == nil {
		return ""
	}

	return pool.UpstreamProxy.ID
}
