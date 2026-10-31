package control

import (
	"context"
	"net/http"
	"strconv"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

func (d *DefaultRequestDispatcher) readResponse(ctx context.Context, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, c2eSubject string, in DispatchInput, c2eSeq uint64, upload *requestBodyUpload) (dispatchResult, *PipelineError) {
	var responseUpload *receipt.ResponseUpload

	if in.Request.ResponseBodyMode == bodyModeReceipt {
		if d.opts.Receipts == nil {
			return dispatchResult{}, &PipelineError{Code: BodyRefUnavailable, Message: "response receipts are not enabled"}
		}

		var err error

		responseUpload, err = d.opts.Receipts.BeginResponse(ctx, in.Identity.DeploymentID)
		if err != nil {
			return dispatchResult{}, &PipelineError{Code: ControlInternalError}
		}
	}

	state := newResponseStreamState(d, route, deadline, c2eSubject, in, c2eSeq, upload)
	state.validateFingerprint = true
	state.result = dispatchResult{status: http.StatusOK, selectedFingerprintProfile: selectedFingerprintForRequest(in.Request), responseUpload: responseUpload}
	sink := decodedResponseSink{dispatcher: d, result: &state.result}
	state.sink = &sink

	defer closeUploadGate(upload)

	_, perr := state.run(ctx, frames)
	if perr != nil {
		if responseUpload != nil {
			responseUpload.Abort(context.WithoutCancel(ctx))
		}

		return state.result, perr
	}

	return d.commitResponseReceipt(ctx, state.result, responseUpload)
}

type responseStreamSink interface {
	onStart(state *responseStreamState, start *strawpb.ResponseStart) *PipelineError
	onData(state *responseStreamState, data *strawpb.DataFrame) (uint64, *PipelineError)
	onTrailers(state *responseStreamState, trailers *strawpb.TrailersFrame) *PipelineError
	onEnd(state *responseStreamState) *PipelineError
	committed() bool
}

type responseStreamState struct {
	dispatcher          *DefaultRequestDispatcher
	validator           *natsx.StreamValidator
	route               RouteOutcome
	deadline            time.Time
	c2eSubject          string
	in                  DispatchInput
	c2eSeq              uint64
	upload              *requestBodyUpload
	uploadErr           <-chan error
	result              dispatchResult
	egressStarted       time.Time
	outboundStarted     bool
	responseStarted     bool
	useUploadCancel     bool
	validateFingerprint bool
	sink                responseStreamSink
}

func newResponseStreamState(d *DefaultRequestDispatcher, route RouteOutcome, deadline time.Time, c2eSubject string, in DispatchInput, c2eSeq uint64, upload *requestBodyUpload) responseStreamState {
	if upload != nil {
		c2eSeq = upload.c2e.seq
	}

	return responseStreamState{
		dispatcher: d,
		validator:  natsx.NewStreamValidator(defaultRequestAttempt, d.initialDownloadCredit(), d.opts.FrameIdleTimeout, d.opts.Now),
		route:      route,
		deadline:   deadline,
		c2eSubject: c2eSubject,
		in:         in,
		c2eSeq:     c2eSeq,
		upload:     upload,
		uploadErr:  uploadErrorChan(upload),
	}
}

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
		s.egressStarted = s.dispatcher.opts.Now()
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

		s.result.egressMs = egressMillis(s.egressStarted, s.dispatcher.opts.Now())

		return true, nil
	default:
		routeFailure(s.dispatcher.opts.Workers, s.route.WorkerID)

		return true, &PipelineError{Code: ProtocolError}
	}
}

type decodedResponseSink struct {
	dispatcher *DefaultRequestDispatcher
	result     *dispatchResult
}

func (s *decodedResponseSink) onStart(_ *responseStreamState, _ *strawpb.ResponseStart) *PipelineError {
	return nil
}

func (s *decodedResponseSink) onData(_ *responseStreamState, data *strawpb.DataFrame) (uint64, *PipelineError) {
	if s.result.responseUpload != nil {
		err := s.result.responseUpload.Write(data.GetData())
		if err != nil {
			return 0, &PipelineError{Code: BodyTooLarge}
		}
	} else {
		s.result.body = append(s.result.body, data.GetData()...)
		if uint64FromInt(len(s.result.body)) > s.dispatcher.opts.MaxInlineResponseBodyBytes {
			return 0, &PipelineError{Code: BodyTooLarge}
		}
	}

	return uint64FromInt(len(data.GetData())), nil
}

func (s *decodedResponseSink) onTrailers(_ *responseStreamState, _ *strawpb.TrailersFrame) *PipelineError {
	return nil
}

func (s *decodedResponseSink) onEnd(_ *responseStreamState) *PipelineError { return nil }
func (s *decodedResponseSink) committed() bool                             { return false }

func (d *DefaultRequestDispatcher) commitResponseReceipt(ctx context.Context, result dispatchResult, upload *receipt.ResponseUpload) (dispatchResult, *PipelineError) {
	if upload == nil {
		return result, nil
	}

	record, err := upload.Commit(ctx)
	if err != nil {
		return result, &PipelineError{Code: ControlInternalError}
	}

	responseSize, err := strconv.ParseUint(strconv.FormatInt(record.SizeBytes, 10), 10, 64)
	if err != nil {
		return result, &PipelineError{Code: ControlInternalError}
	}

	result.responseReceiptID = record.ID
	result.responseReceiptSHA256 = record.SHA256Hex
	result.size = responseSize
	result.responseUpload = nil

	return result, nil
}

func (d *DefaultRequestDispatcher) sendCancel(c2eSubject string, in DispatchInput, deadline time.Time, seq uint64, reason string) {
	if d.opts.NATS == nil {
		return
	}

	_ = d.publishFrame(c2eSubject, in, deadline, &strawpb.StreamFrame{
		StreamSeq: seq,
		Attempt:   defaultRequestAttempt,
		Payload:   &strawpb.StreamFrame_Cancel{Cancel: &strawpb.CancelFrame{Reason: reason}},
	})
}

func (d *DefaultRequestDispatcher) sendDownloadCredit(c2eSubject string, in DispatchInput, deadline time.Time, seq, bytes uint64) uint64 {
	if bytes == 0 || d.opts.NATS == nil {
		return seq
	}

	_ = d.publishFrame(c2eSubject, in, deadline, &strawpb.StreamFrame{
		StreamSeq: seq,
		Attempt:   defaultRequestAttempt,
		Payload:   &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: bytes}},
	})
	_ = d.opts.NATS.Flush()

	return seq + 1
}

func (d *DefaultRequestDispatcher) initialDownloadCredit() uint64 {
	return min(d.opts.InitialDownloadCreditBytes, d.opts.MaxInflightDownloadBytes)
}

func (d *DefaultRequestDispatcher) validateRouteResponseFrame(route RouteOutcome, frame *strawpb.StreamFrame, outboundStarted, responseStarted *bool) *PipelineError {
	switch payload := frame.GetPayload().(type) {
	case *strawpb.StreamFrame_OutboundStart:
		return d.validateOutboundStartFrame(route, payload.OutboundStart, outboundStarted)
	case *strawpb.StreamFrame_ResponseStart:
		return d.validateResponseStart(route, outboundStarted, responseStarted)
	case *strawpb.StreamFrame_Data:
		return d.validateResponseDataFrame(route, responseStarted)
	case *strawpb.StreamFrame_End:
		return d.validateResponseEndFrame(route, payload.End, outboundStarted, responseStarted)
	default:
		return nil
	}
}

func (d *DefaultRequestDispatcher) validateOutboundStartFrame(route RouteOutcome, frame *strawpb.OutboundStartFrame, outboundStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && *outboundStarted {
		return d.routeProtocolFailure(route, "duplicate outbound start frame")
	}

	if frame.GetUpstreamProxyId() != route.UpstreamProxyID {
		return d.routeProtocolFailure(route, "executed upstream proxy did not match selected route")
	}

	*outboundStarted = true

	return nil
}

func (d *DefaultRequestDispatcher) validateResponseStart(route RouteOutcome, outboundStarted, responseStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && !*outboundStarted {
		return d.routeProtocolFailure(route, "response started before outbound start")
	}

	if route.ProtocolMinor >= upstreamProxyProtocolMinor && *responseStarted {
		return d.routeProtocolFailure(route, "duplicate response start frame")
	}

	*responseStarted = true

	return nil
}

func (d *DefaultRequestDispatcher) validateResponseDataFrame(route RouteOutcome, responseStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && !*responseStarted {
		return d.routeProtocolFailure(route, "response data arrived before response start")
	}

	return nil
}

func (d *DefaultRequestDispatcher) validateResponseEndFrame(route RouteOutcome, frame *strawpb.EndFrame, outboundStarted, responseStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && frame.GetSuccess() && (!*outboundStarted || !*responseStarted) {
		return d.routeProtocolFailure(route, "successful end arrived before response start")
	}

	return nil
}

func (d *DefaultRequestDispatcher) routeProtocolFailure(route RouteOutcome, message string) *PipelineError {
	routeFailure(d.opts.Workers, route.WorkerID)

	return &PipelineError{Code: ProtocolError, Message: message}
}

func acceptedResponseFrame(outcome natsx.FrameOutcome) (bool, bool, *PipelineError) {
	if outcome == natsx.FrameDuplicate || outcome == natsx.FrameAfterTerminal {
		return false, false, nil
	}

	if outcome != natsx.FrameAccepted {
		return false, true, &PipelineError{Code: ProtocolError}
	}

	return true, false, nil
}

func (d *DefaultRequestDispatcher) executorError(route RouteOutcome, frame *strawpb.ErrorFrame) *PipelineError {
	code, violation := ValidateExecutorError(frame.GetCode())
	if violation {
		routeFailure(d.opts.Workers, route.WorkerID)
	}

	return errorFramePipelineError(code, frame)
}

func (d *DefaultRequestDispatcher) streamLost(route RouteOutcome, code ErrorCode) *PipelineError {
	routeFailure(d.opts.Workers, route.WorkerID)

	if code == TransportUnavailable {
		d.opts.Metrics.IncNATSError(errorCodeLabel(code))
	}

	return &PipelineError{Code: code}
}

func (d *DefaultRequestDispatcher) natsDisconnected() bool {
	return d.opts.NATS != nil && !d.opts.NATS.IsConnected()
}

func egressMillis(start, end time.Time) int64 {
	if start.IsZero() {
		return 0
	}

	return millisSince(start, end)
}
