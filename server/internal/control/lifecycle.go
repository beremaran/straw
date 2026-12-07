package control

import (
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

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

func ValidateExecutorError(code strawpb.ErrorCode) (strawpb.ErrorCode, bool) {
	if _, ok := executorEmittableCodes[code]; ok {
		return code, false
	}

	return strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, true
}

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

func ackDeadline(now time.Time, ackTimeoutDuration time.Duration, totalDeadline time.Time) time.Time {
	deadline := now.Add(ackTimeoutDuration)
	if !totalDeadline.IsZero() && !deadline.Before(totalDeadline) {
		return totalDeadline
	}

	return deadline
}
