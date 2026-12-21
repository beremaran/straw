package egress

import (
	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

func emitOrBatch(frame *strawpb.StreamFrame, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	if send != nil {
		send(frame)

		return nil
	}

	return []*strawpb.StreamFrame{frame}
}

func emitOrAppend(frames []*strawpb.StreamFrame, frame *strawpb.StreamFrame, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	if send != nil {
		send(frame)

		return frames
	}

	return append(frames, frame)
}

func responseStatus(status int) (uint32, *executionError) {
	if status < 0 || status > 999 {
		return 0, executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, executorInternalFact)
	}

	return uint32(status), nil
}

func errorFrameFor(failure *executionError) *strawpb.ErrorFrame {
	errFrame := &strawpb.ErrorFrame{
		Code: failure.code,
		Fact: failure.fact,
	}
	if failure.timeoutType != strawpb.TimeoutType_TIMEOUT_TYPE_UNSPECIFIED {
		errFrame.TimeoutType = &failure.timeoutType
	}

	if failure.upstreamStatus != nil {
		status := *failure.upstreamStatus
		errFrame.UpstreamStatus = &status
	}

	return errFrame
}
