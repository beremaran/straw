package control

import (
	"context"
	"io"
	"net/http"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

func (d *DefaultRequestDispatcher) streamTunnel(ctx context.Context, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, c2eSubject string, in DispatchInput, c2eSeq uint64, upload *requestBodyUpload, rw io.Writer) (dispatchResult, *PipelineError, bool) {
	state := tunnelStreamState{
		dispatcher: d,
		validator:  sdkegress.NewStreamValidator(defaultRequestAttempt, d.initialDownloadCredit(), d.opts.FrameIdleTimeout, d.opts.Now),
		route:      route,
		deadline:   deadline,
		c2eSubject: c2eSubject,
		in:         in,
		c2eSeq:     c2eSeq,
		upload:     upload,
		uploadErr:  uploadErrorChan(upload),
		rw:         rw,
	}
	if upload != nil {
		state.c2eSeq = upload.c2e.seq
	}
	defer closeUploadGate(upload)

	ticker := time.NewTicker(responseFrameCheckInterval)
	defer ticker.Stop()

	deadlineTimer := time.NewTimer(time.Until(deadline))
	defer deadlineTimer.Stop()

	for {
		done, perr := state.next(ctx, ticker.C, deadlineTimer.C, frames)
		if done || perr != nil {
			return state.result, perr, state.established
		}
	}
}

type tunnelStreamState struct {
	dispatcher      *DefaultRequestDispatcher
	validator       *sdkegress.StreamValidator
	route           RouteOutcome
	deadline        time.Time
	c2eSubject      string
	in              DispatchInput
	c2eSeq          uint64
	upload          *requestBodyUpload
	uploadErr       <-chan error
	rw              io.Writer
	result          dispatchResult
	egressStart     time.Time
	established     bool
	outboundStarted bool
	responseStarted bool
}

func (s *tunnelStreamState) next(ctx context.Context, ticks, deadlineTimer <-chan time.Time, frames <-chan *strawpb.StreamFrame) (bool, *PipelineError) {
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
	case frame := <-frames:
		return s.accept(frame)
	}
}

func (s *tunnelStreamState) accept(frame *strawpb.StreamFrame) (bool, *PipelineError) {
	ok, done, perr := acceptedResponseFrame(s.validator.Accept(frame))
	if !ok || done {
		return done, perr
	}

	if perr := s.dispatcher.validateRouteResponseFrame(s.route, frame, &s.outboundStarted, &s.responseStarted); perr != nil {
		return true, perr
	}

	if credit := frame.GetCredit(); credit != nil {
		s.acceptCredit(credit)

		return false, nil
	}

	return s.acceptPayload(frame)
}

func (s *tunnelStreamState) acceptCredit(credit *strawpb.CreditFrame) {
	if s.upload != nil {
		s.upload.gate.grant(credit.GetUploadCreditBytes())
	}
}

func (s *tunnelStreamState) acceptPayload(frame *strawpb.StreamFrame) (bool, *PipelineError) {
	switch p := frame.GetPayload().(type) {
	case *strawpb.StreamFrame_OutboundStart:
		s.egressStart = s.dispatcher.opts.Now()
	case *strawpb.StreamFrame_ResponseStart:
		return false, s.acceptResponseStart(p.ResponseStart)
	case *strawpb.StreamFrame_Data:
		return false, s.acceptData(p.Data)
	case *strawpb.StreamFrame_Error:
		return true, s.dispatcher.executorError(s.route, p.Error)
	case *strawpb.StreamFrame_Cancelled:
		return true, &PipelineError{Code: Cancelled}
	case *strawpb.StreamFrame_End:
		return s.acceptEnd()
	default:
		routeFailure(s.dispatcher.opts.Workers, s.route.WorkerID)

		return true, &PipelineError{Code: ProtocolError}
	}

	return false, nil
}

func (s *tunnelStreamState) acceptResponseStart(start *strawpb.ResponseStart) *PipelineError {
	if s.established || start.GetStatus() != http.StatusOK {
		return &PipelineError{Code: ProtocolError}
	}

	_, err := io.WriteString(s.rw, "HTTP/1.1 200 Connection Established\r\n\r\n")
	if err != nil {
		return &PipelineError{Code: Cancelled}
	}

	s.established = true
	s.result.status = http.StatusOK

	return nil
}

func (s *tunnelStreamState) acceptData(data *strawpb.DataFrame) *PipelineError {
	if !s.established {
		return &PipelineError{Code: ProtocolError}
	}

	n, err := s.rw.Write(data.GetData())
	if err != nil || n != len(data.GetData()) {
		s.cancel("client_disconnect")

		return &PipelineError{Code: Cancelled}
	}

	written := uint64FromInt(n)
	s.result.size += written

	if s.upload != nil {
		s.upload.c2e.credit(written)
	} else {
		s.c2eSeq = s.dispatcher.sendDownloadCredit(s.c2eSubject, s.in, s.deadline, s.c2eSeq, written)
	}

	s.validator.GrantCredit(written)

	return nil
}

func (s *tunnelStreamState) acceptEnd() (bool, *PipelineError) {
	if !s.established {
		return true, &PipelineError{Code: ProtocolError}
	}

	s.result.egressMs = egressMillis(s.egressStart, s.dispatcher.opts.Now())

	return true, nil
}

func (s *tunnelStreamState) cancel(reason string) {
	if s.upload != nil {
		s.upload.c2e.cancel(reason)

		return
	}

	s.dispatcher.sendCancel(s.c2eSubject, s.in, s.deadline, s.c2eSeq, reason)
}
