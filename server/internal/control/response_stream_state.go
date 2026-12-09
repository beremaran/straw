package control

import (
	"context"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func (s *responseStreamState) run(ctx context.Context, frames <-chan *strawpb.StreamFrame) (bool, *PipelineError) {
	ticker := time.NewTicker(responseFrameCheckInterval)
	defer ticker.Stop()

	deadlineTimer := time.NewTimer(time.Until(s.deadline))
	defer deadlineTimer.Stop()

	for {
		done, perr := s.next(ctx, ticker.C, deadlineTimer.C, frames)
		if done || perr != nil {
			return s.sink.committed(), perr
		}
	}
}

func (s *responseStreamState) next(ctx context.Context, ticks, deadlineTimer <-chan time.Time, frames <-chan *strawpb.StreamFrame) (bool, *PipelineError) {
	select {
	case <-ctx.Done():
		s.cancel("client_cancelled")

		return true, &PipelineError{Code: Cancelled}
	case err := <-s.uploadErr:
		s.uploadErr = nil
		if perr := requestStreamPipelineErrorOrNil(err); perr != nil {
			s.cancel("client_upload_failed")

			return true, perr
		}

		return false, nil
	case <-deadlineTimer:
		s.cancel("deadline_exceeded")

		return true, &PipelineError{Code: TimeoutExceeded, TimeoutType: timeoutTypeTotalDeadline}
	case <-ticks:
		if s.dispatcher.natsDisconnected() {
			return false, s.dispatcher.streamLost(s.route, TransportUnavailable)
		}

		if s.validator.IdleExpired() {
			s.cancel("idle_timeout")

			return false, &PipelineError{Code: TimeoutExceeded, TimeoutType: timeoutTypeIdle}
		}

		return false, nil
	case frame, ok := <-frames:
		if !ok {
			return true, s.dispatcher.streamLost(s.route, WorkerDisconnected)
		}

		return s.accept(frame)
	}
}

func (s *responseStreamState) cancel(reason string) {
	if s.useUploadCancel && s.upload != nil {
		s.upload.c2e.cancel(reason)

		return
	}

	s.dispatcher.sendCancel(s.c2eSubject, s.in, s.deadline, s.c2eSeq, reason)
}

func (s *responseStreamState) accept(frame *strawpb.StreamFrame) (bool, *PipelineError) {
	accepted, done, perr := acceptedResponseFrame(s.validator.Accept(frame))
	if !accepted || done {
		return done, perr
	}

	if perr := s.dispatcher.validateRouteResponseFrame(s.route, frame, &s.outboundStarted, &s.responseStarted); perr != nil {
		return true, perr
	}

	if credit := frame.GetCredit(); credit != nil {
		if s.upload != nil {
			s.upload.gate.grant(credit.GetUploadCreditBytes())
		}

		return false, nil
	}

	return s.acceptPayload(frame)
}

func (s *responseStreamState) acceptPayload(frame *strawpb.StreamFrame) (bool, *PipelineError) {
	switch payload := frame.GetPayload().(type) {
	case *strawpb.StreamFrame_OutboundStart:
		s.egressStarted = time.Now()
		if s.validateFingerprint {
			s.result.executedFingerprintProfile = payload.OutboundStart.GetExecutedFingerprintProfile()
		}

		if s.validateFingerprint && !validateExecutedFingerprint(s.result.selectedFingerprintProfile, s.result.executedFingerprintProfile) {
			return true, &PipelineError{Code: ProtocolError, Message: executedFingerprintMismatchMessage}
		}
	case *strawpb.StreamFrame_ResponseStart:
		s.result.status = payload.ResponseStart.GetStatus()
		s.result.headers = payload.ResponseStart.GetHeaders()

		return false, s.sink.onStart(s, payload.ResponseStart)
	case *strawpb.StreamFrame_Data:
		return s.acceptData(payload.Data)
	case *strawpb.StreamFrame_Trailers:
		return false, s.sink.onTrailers(s, payload.Trailers)
	default:
		return s.acceptTerminal(frame)
	}

	return false, nil
}

func (s *responseStreamState) acceptData(data *strawpb.DataFrame) (bool, *PipelineError) {
	written, perr := s.sink.onData(s, data)
	if perr != nil {
		return true, perr
	}

	s.result.size += written

	if s.upload != nil {
		s.upload.c2e.credit(written)
		s.c2eSeq = s.upload.c2e.seq
	} else {
		s.c2eSeq = s.dispatcher.sendDownloadCredit(s.c2eSubject, s.in, s.deadline, s.c2eSeq, written)
	}

	s.validator.GrantCredit(written)

	return false, nil
}

func (s *responseStreamState) acceptTerminal(frame *strawpb.StreamFrame) (bool, *PipelineError) {
	switch payload := frame.GetPayload().(type) {
	case *strawpb.StreamFrame_Error:
		return true, s.dispatcher.executorError(s.route, payload.Error)
	case *strawpb.StreamFrame_Cancelled:
		return true, &PipelineError{Code: Cancelled}
	case *strawpb.StreamFrame_End:
		if perr := s.sink.onEnd(s); perr != nil {
			return true, perr
		}

		s.result.egressMs = egressMillis(s.egressStarted, time.Now())

		return true, nil
	default:
		s.dispatcher.opts.Workers.RecordFailure(s.route.WorkerID)

		return true, &PipelineError{Code: ProtocolError}
	}
}
