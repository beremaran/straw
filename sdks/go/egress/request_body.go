package egress

import (
	"context"
	"strings"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func (w *Worker) readRequestBody(ctx context.Context, validator *StreamValidator, frames <-chan *strawpb.StreamFrame, expectedUploadBytes int64, deploymentID, requestID string) (*strawpb.RequestStart, []byte, *strawpb.ErrorFrame, bool) {
	state := &requestBodyState{deploymentID: deploymentID, requestID: requestID, refs: w.bodyRefs}
	if expectedUploadBytes > 0 {
		state.expected = uint64(expectedUploadBytes)
	}

	ticker := time.NewTicker(idleCheckInterval)
	defer ticker.Stop()

	for !state.complete() {
		select {
		case <-ctx.Done():
			return nil, nil, nil, false
		case frame := <-frames:
			if !state.accept(ctx, validator, frame) {
				return nil, nil, state.failure, state.failure != nil
			}
		case <-ticker.C:
			if validator.IdleExpired() {
				return nil, nil, nil, false
			}
		}
	}

	return state.start, state.body, nil, true
}

type requestBodyState struct {
	start        *strawpb.RequestStart
	body         []byte
	received     uint64
	expected     uint64
	deploymentID string
	requestID    string
	refs         BodyRefResolver
	failure      *strawpb.ErrorFrame
}

func (s *requestBodyState) complete() bool {
	return s.start != nil && s.received >= s.expected
}

func (s *requestBodyState) accept(ctx context.Context, validator *StreamValidator, frame *strawpb.StreamFrame) bool {
	outcome := validator.Accept(frame)
	if outcome == FrameDuplicate {
		return true
	}

	if outcome != FrameAccepted {
		return false
	}

	switch p := frame.GetPayload().(type) {
	case *strawpb.StreamFrame_RequestStart:
		s.start = p.RequestStart
	case *strawpb.StreamFrame_Data:
		s.body = append(s.body, p.Data.GetData()...)
		s.received += uint64(len(p.Data.GetData()))
	case *strawpb.StreamFrame_BodyRef:
		return s.acceptBodyRef(ctx, p.BodyRef)
	case *strawpb.StreamFrame_Credit:
	default:
		return false
	}

	return true
}

func (s *requestBodyState) acceptBodyRef(ctx context.Context, frame *strawpb.BodyRefFrame) bool {
	if s.start == nil || s.refs == nil {
		return false
	}

	if !bodyRefObjectKeyScoped(frame, s.deploymentID, s.requestID) {
		s.failure = &strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_BODY_REF_UNAVAILABLE, Fact: "body_ref_scope_mismatch"}

		return false
	}

	body, failure := s.refs.DownloadBodyRef(ctx, frame)
	if failure != nil {
		s.failure = failure

		return false
	}

	s.body = body
	s.received = uint64(len(body))

	return true
}

func bodyRefObjectKeyScoped(frame *strawpb.BodyRefFrame, deploymentID, requestID string) bool {
	key := frame.GetS3().GetObjectKey()

	return strings.HasPrefix(key, "deployment/"+deploymentID+"/request/"+requestID+"/request/")
}
