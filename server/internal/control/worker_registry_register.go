package control

import (
	"context"
	"fmt"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	sdkegress "github.com/beremaran/straw/sdks/go/egress"
	"github.com/beremaran/straw/sdks/go/egressproto"
	"github.com/beremaran/straw/server/internal/config"
	"github.com/beremaran/straw/server/internal/fingerprint"
)

func registerWithProtocol(ctx context.Context, r *WorkerRegistry, req *strawpb.RegisterRequest, protocolMajor, protocolMinor uint32) (RegisterOutcome, error) {
	if req == nil || !validWorkerID(req.GetWorkerId()) {
		return RegisterOutcome{Reason: rejectInvalidWorkerID}, nil
	}

	if protocolMajor != egressproto.ProtocolMajor || protocolMinor > egressproto.ProtocolMinor {
		return RegisterOutcome{Reason: rejectIncompatibleProto}, nil
	}

	ingressModes, countries, reason := validateRegistrationCapabilities(req, protocolMinor)
	if reason != "" {
		return RegisterOutcome{Reason: reason}, nil
	}

	sessionID, err := newWorkerSessionID()
	if err != nil {
		return RegisterOutcome{}, err
	}

	r.mu.Lock()
	pools, poolReason := deploymentPools(req.GetAllowedPools(), r.pools, protocolMinor)

	r.mu.Unlock()

	if poolReason != "" {
		return RegisterOutcome{Reason: poolReason}, nil
	}

	session := &workerSession{
		SessionID: sessionID, ExecutorType: errorCategoryEgress,
		SupportedProtocolMinor: protocolMinor, ProtocolMinor: min(egressproto.ProtocolMinor, protocolMinor),
		Pools: pools, Tags: append([]string(nil), req.GetTags()...), Countries: countries,
		Regions: append([]string(nil), req.GetRegions()...), IPTypes: append([]string(nil), req.GetIpTypes()...),
		IngressModes:                 ingressModes,
		SupportedFingerprintProfiles: append([]string(nil), req.GetSupportedFingerprintProfiles()...),
		MaxConcurrency:               req.GetMaxConcurrency(), Health: strawpb.WorkerHealth_WORKER_HEALTH_READY,
		Draining: req.GetInitialDraining(), RegisteredAt: r.now(),
	}

	err = r.store.putWorker(ctx, req.GetWorkerId(), *session, r.storeTTL)
	if err != nil {
		return RegisterOutcome{}, fmt.Errorf("store worker session: %w", err)
	}

	return RegisterOutcome{OK: true, SessionID: sessionID}, nil
}

func validateRegistrationCapabilities(req *strawpb.RegisterRequest, protocolMinor uint32) ([]string, []string, string) {
	if req.GetExecutorType() != strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS {
		return nil, nil, rejectCapabilityScope
	}

	ingressModes, ok := ingressModeNames(req.GetSupportedIngressModes())
	if !ok {
		return nil, nil, rejectCapabilityScope
	}

	countries, ok := normalizedRegistrationCountries(req.GetCountries())
	if !ok {
		return nil, nil, rejectCapabilityScope
	}

	if reason := rejectFingerprintProfileCapabilities(req, protocolMinor); reason != "" {
		return nil, nil, reason
	}

	return ingressModes, countries, ""
}

func normalizedRegistrationCountries(values []string) ([]string, bool) {
	out := make([]string, 0, len(values))
	for _, value := range values {
		normalized, ok := config.NormalizeCountryCode(value)
		if !ok {
			return nil, false
		}

		out = append(out, normalized)
	}

	return out, true
}

func ingressModeNames(values []strawpb.IngressMode) ([]string, bool) {
	modes := make([]string, 0, len(values))
	for _, value := range values {
		name, ok := sdkegress.IngressModeREST[value]
		if !ok {
			return nil, false
		}

		modes = append(modes, name)
	}

	return modes, true
}

func rejectFingerprintProfileCapabilities(req *strawpb.RegisterRequest, protocolMinor uint32) string {
	profiles := req.GetSupportedFingerprintProfiles()
	if len(profiles) == 0 {
		return ""
	}

	if protocolMinor < 1 || len(profiles) > len(fingerprint.Names()) {
		return rejectCapabilityScope
	}

	seen := make(map[string]struct{}, len(profiles))
	for _, profile := range profiles {
		if !fingerprint.Contains(profile) {
			return rejectCapabilityScope
		}

		if _, duplicate := seen[profile]; duplicate {
			return rejectCapabilityScope
		}

		seen[profile] = struct{}{}
	}

	return ""
}
