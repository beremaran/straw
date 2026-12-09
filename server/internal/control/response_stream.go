package control

import (
	"context"
	"net/http"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

func (d *DefaultRequestDispatcher) readResponse(ctx context.Context, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, c2eSubject string, in DispatchInput, c2eSeq uint64, upload *requestBodyUpload) (dispatchResult, *PipelineError) {
	var responseUpload *receipt.ResponseUpload

	if in.Request.ResponseBodyMode == BodyModeReceipt {
		if d.opts.Receipts == nil {
			return dispatchResult{}, &PipelineError{Code: BodyRefUnavailable, Message: "response receipts are not enabled"}
		}

		var err error

		responseUpload, err = d.opts.Receipts.BeginResponse(ctx, config.DefaultDeploymentID)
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
	validator           *sdkegress.StreamValidator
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
		validator:  sdkegress.NewStreamValidator(d.initialDownloadCredit(), sdkegress.FrameIdleTimeout, time.Now),
		route:      route,
		deadline:   deadline,
		c2eSubject: c2eSubject,
		in:         in,
		c2eSeq:     c2eSeq,
		upload:     upload,
		uploadErr:  uploadErrorChan(upload),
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
