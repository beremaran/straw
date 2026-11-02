package control

import (
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

// executorEmittableCodes is the set of ErrorCodes an executor is permitted to
// send in an ErrorFrame (docs/public/architecture.md "Executor Error Reporting"). Any
// other code is a protocol violation mapped to executor_internal_error and
// counted toward worker cooldown.
var executorEmittableCodes = map[strawpb.ErrorCode]struct{}{
	strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED:          {},
	strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED:            {},
	strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT:     {},
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE:        {},
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE:        {},
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED: {},
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECT_TIMEOUT:    {},
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET:              {},
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE:      {},
	strawpb.ErrorCode_ERROR_CODE_STREAM_UPLOAD_ABORTED:       {},
	strawpb.ErrorCode_ERROR_CODE_STREAM_DOWNLOAD_ABORTED:     {},
	strawpb.ErrorCode_ERROR_CODE_BODY_REF_UNAVAILABLE:        {},
	strawpb.ErrorCode_ERROR_CODE_BODY_TOO_LARGE:              {},
	strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR:     {},
}

const (
	baselineFingerprintEvidence        = "baseline"
	executedFingerprintMismatchMessage = "executed fingerprint profile mismatch"
)

// ValidateExecutorError maps an ErrorFrame code to the outcome code Control
// records. In-set codes pass through unchanged; any out-of-set code (including
// UNSPECIFIED) maps to executor_internal_error and is flagged as a protocol
// violation the caller must count toward worker cooldown
// (docs/public/architecture.md, docs/public/architecture.md "Error mapping" row).
func ValidateExecutorError(code strawpb.ErrorCode) (strawpb.ErrorCode, bool) {
	if _, ok := executorEmittableCodes[code]; ok {
		return code, false
	}

	return strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, true
}

// validateExecutedFingerprint enforces the wire invariant that a named
// profile emitted by Egress must be the exact profile Control selected. Empty
// executed values remain accepted for the legacy baseline-only workers; the
// official worker emits "baseline" for new baseline executions.
func validateExecutedFingerprint(selected, executed string) bool {
	if selected == baselineFingerprintEvidence && executed == "" {
		return true
	}

	return selected == executed
}

func selectedFingerprintForRequest(req *ValidatedRequest) string {
	if req == nil || req.Fingerprint == "" || req.Fingerprint == defaultFingerprintProfileName {
		return baselineFingerprintEvidence
	}

	return req.Fingerprint
}

// ackDeadline is a small helper for callers enforcing the assignment ack
// timeout bounded by the remaining total deadline (docs/public/architecture.md "Timeout
// Hierarchy"). It returns the earlier of now+ackTimeout and the total deadline.
func ackDeadline(now time.Time, ackTimeoutDuration time.Duration, totalDeadline time.Time) time.Time {
	deadline := now.Add(ackTimeoutDuration)
	if !totalDeadline.IsZero() && !deadline.Before(totalDeadline) {
		return totalDeadline
	}

	return deadline
}
