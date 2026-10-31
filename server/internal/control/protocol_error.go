package control

import (
	"math"
	"strconv"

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
	if code == strawpb.AssignAckCode_ASSIGN_ACK_REJECTED_CAPACITY {
		return &PipelineError{Code: ExecutorCapacityExhausted}
	}

	return &PipelineError{Code: RouteUnavailable}
}

func canFallbackBeforeRequestStart(code ErrorCode) bool {
	return code == AssignmentTimeout || code == ExecutorCapacityExhausted || code == RouteUnavailable
}

func errorFramePipelineError(code strawpb.ErrorCode, frame *strawpb.ErrorFrame) *PipelineError {
	perr := &PipelineError{
		Code:         ErrorCode(code),
		Message:      frame.GetMessage(),
		RetryAfterMs: retryAfterMs(frame.GetRetryAfterMs()),
		Details:      frame.GetDetails(),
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

func retryAfterMs(v uint64) int64 {
	if v > math.MaxInt64 {
		return math.MaxInt64
	}

	return int64(v)
}

func frameChunkSize(bodyLen int, limit uint64) int {
	if limit == 0 {
		return bodyLen
	}

	n, err := strconv.Atoi(strconv.FormatUint(limit, 10))
	if err != nil || n > bodyLen {
		return bodyLen
	}

	return n
}
