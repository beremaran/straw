package egress

import (
	"fmt"
	"slices"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func BuildRegisterRequest(id Identity, caps Capabilities) (*strawpb.RegisterRequest, error) {
	executorType, ok := executorType(id.ExecutorType)
	if !ok {
		return nil, fmt.Errorf("%w %q", errUnsupportedExecutorType, id.ExecutorType)
	}

	modes, ok := ingressModes(caps.SupportedIngressModes)
	if !ok {
		return nil, errUnsupportedIngressMode
	}

	pools := caps.AllowedPools
	if slices.Contains(pools, nil) {
		pools = slices.Clone(pools)
		for i, pool := range pools {
			if pool == nil {
				pools[i] = &strawpb.RegisterRequest_PoolRef{}
			}
		}
	}

	req := &strawpb.RegisterRequest{
		WorkerId:                     id.WorkerID,
		ExecutorType:                 executorType,
		AllowedPools:                 pools,
		Tags:                         caps.Tags,
		Countries:                    caps.Countries,
		Regions:                      caps.Regions,
		IpTypes:                      caps.IPTypes,
		SupportedIngressModes:        modes,
		SupportedFingerprintProfiles: slices.Clone(caps.SupportedFingerprintProfiles),
		MaxConcurrency:               caps.MaxConcurrency,
		InitialDraining:              caps.InitialDraining,
	}

	return req, nil
}

func executorType(value string) (strawpb.ExecutorType, bool) {
	executor, ok := ExecutorTypeFromREST[value]

	return executor, ok
}

func ingressModes(values []string) ([]strawpb.IngressMode, bool) {
	modes := make([]strawpb.IngressMode, 0, len(values))
	for _, value := range values {
		mode, ok := IngressModeFromREST[value]
		if !ok {
			return nil, false
		}

		modes = append(modes, mode)
	}

	return modes, true
}

func BuildHeartbeat(args HeartbeatArgs) *strawpb.HeartbeatRequest {
	return &strawpb.HeartbeatRequest{
		WorkerId:          args.Identity.WorkerID,
		SessionId:         args.SessionID,
		Health:            args.Health,
		ActiveRequests:    args.ActiveRequests,
		AvailableCapacity: args.AvailableCapacity,
		MaxConcurrency:    args.MaxConcurrency,
		Draining:          args.Draining,
	}
}

func EvaluateAssignment(req *strawpb.AssignRequest, capacity Capacity) strawpb.AssignAckCode {
	if ValidateAssignRequest(req) != nil {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_ERROR
	}

	if capacity.Draining {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_DRAINING
	}

	if !capacity.supportsMode(req.GetMode()) {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_UNSUPPORTED
	}

	if !capacity.hasCapacity() {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_CAPACITY
	}

	return strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED
}
