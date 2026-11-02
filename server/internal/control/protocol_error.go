package control

import (
	"maps"
	"math"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func routeError(code ErrorCode) *PipelineError {
	if _, ok := ErrorRegistry[code]; !ok {
		code = RouteUnavailable
	}

	return &PipelineError{Code: code}
}

func validationPipelineError(verr *ValidationError) *PipelineError {
	code := verr.Code
	if _, ok := ErrorRegistry[code]; !ok {
		code = InvalidRequest
	}

	return &PipelineError{Code: code, Message: verr.Message, Details: verr.Details}
}

func assignRejectError(code strawpb.AssignAckCode) *PipelineError {
	if code == strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_CAPACITY {
		return &PipelineError{Code: ExecutorCapacityExhausted}
	}

	return &PipelineError{Code: RouteUnavailable}
}

func canFallbackBeforeRequestStart(code ErrorCode) bool {
	return code == AssignmentTimeout || code == ExecutorCapacityExhausted || code == RouteUnavailable
}

func errorFramePipelineError(code strawpb.ErrorCode, frame *strawpb.ErrorFrame) *PipelineError {
	perr := &PipelineError{
		Code:    ErrorCode(code),
		Message: frame.GetMessage(),
		Details: frame.GetDetails(),
	}
	if retry := frame.GetRetry(); retry != nil {
		perr.RetryAfterMs = retryAfterMs(retry.GetRetryAfterMs())
	}

	if frame.GetFact() != "" {
		perr.Details = cloneErrorDetails(perr.Details)
		perr.Details["fact"] = frame.GetFact()
	}

	if frame.TimeoutType != nil {
		perr.TimeoutType = timeoutTypeName(frame.GetTimeoutType())
	}

	if frame.UpstreamStatus != nil {
		status := frame.GetUpstreamStatus()
		perr.UpstreamStatus = &status
	}

	return perr
}

func cloneErrorDetails(details map[string]string) map[string]string {
	cloned := make(map[string]string, len(details)+1)
	maps.Copy(cloned, details)

	return cloned
}

func retryAfterMs(v uint64) int64 {
	if v > math.MaxInt64 {
		return math.MaxInt64
	}

	return int64(v)
}

func frameChunkSize(bodyLen int, limit uint64) int {
	if limit == 0 || bodyLen <= 0 {
		return bodyLen
	}

	if limit > math.MaxInt {
		return bodyLen
	}

	n := int(limit)
	if n > bodyLen {
		return bodyLen
	}

	return n
}
