package egress

import (
	"errors"
	"net/http"
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

const headerContentLength = "content-length"

func validateStart(start *strawpb.RequestStart, mode strawpb.RequestMode) *executionError {
	err := validateRequestStart(start)
	if err != nil {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	if mode == strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL {
		failure := validateRequestMethod(start, true)
		if failure != nil {
			return failure
		}
	}

	failure := validateDestinationResolutionMode(start)
	if failure != nil {
		return failure
	}

	return validateModeFields(start, mode)
}

func validateModeFields(start *strawpb.RequestStart, mode strawpb.RequestMode) *executionError {
	switch mode {
	case strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP:
		return validateRequestMethod(start, false)
	case strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL:
		return validateTunnelStartFields(start)
	case strawpb.RequestMode_REQUEST_MODE_UNSPECIFIED:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	default:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}
}

func validateRequestMethod(start *strawpb.RequestStart, wantConnect bool) *executionError {
	if strings.EqualFold(start.GetMethod(), http.MethodConnect) != wantConnect {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	return nil
}

func validateDestinationResolutionMode(start *strawpb.RequestStart) *executionError {
	mode := start.GetDestinationPolicy().GetResolutionMode()
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL && mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, unsupportedModeFact)
	}

	return nil
}

func validateTunnelStartFields(start *strawpb.RequestStart) *executionError {
	if start.GetFingerprintInstruction().GetProfileName() != "" {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT, unsupportedFingerprint)
	}

	if len(start.GetInjectionOperations()) != 0 || len(start.GetHeaders()) != 0 {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	return nil
}

var errInvalidWireRequest = errors.New("invalid wire request")

func validateRequestStart(start *strawpb.RequestStart) error {
	if start == nil || start.GetDestinationPolicy() == nil {
		return errInvalidWireRequest
	}

	policy := start.GetDestinationPolicy()
	if !validServerDestinationPolicy(policy) {
		return errInvalidWireRequest
	}

	remote := policy.GetResolutionMode() == strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE
	if remote != (start.GetUpstreamProxy() != nil) {
		return errInvalidWireRequest
	}

	if remote && !upstreamproxy.ValidInstruction(start.GetUpstreamProxy()) {
		return errInvalidWireRequest
	}

	return nil
}
