package control

import (
	"errors"
	"io"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func uploadErrorChan(upload *requestBodyUpload) <-chan error {
	if upload == nil {
		return nil
	}

	return upload.err
}

func closeUploadGate(upload *requestBodyUpload) {
	if upload == nil {
		return
	}

	upload.gate.close()
}

func streamingRequestBodyReadError(err error) error {
	if err == nil || errors.Is(err, io.EOF) {
		return nil
	}

	return &requestStreamError{perr: &PipelineError{Code: BodyTooLarge}, err: err}
}

func (d *DefaultRequestDispatcher) sendRequestBody(subject string, in DispatchInput, deadline time.Time, seq uint64) (uint64, error) {
	body := in.Request.BodyData
	if len(body) == 0 {
		return seq, nil
	}

	return d.sendRequestDataFrames(subject, in, deadline, seq, body)
}

func (d *DefaultRequestDispatcher) sendRequestDataFrames(subject string, in DispatchInput, deadline time.Time, seq uint64, body []byte) (uint64, error) {
	offset := uint64(0)

	for len(body) > 0 {
		seq++
		n := frameChunkSize(len(body), d.opts.MaxFrameDataBytes)
		chunk := body[:n]
		body = body[n:]

		err := d.publishFrame(subject, in, deadline, &strawpb.StreamFrame{
			StreamSeq: seq,
			Payload:   &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: chunk}},
		})
		if err != nil {
			return 0, err
		}

		offset += uint64(len(chunk))
	}

	return seq, nil
}

type requestStreamError struct {
	perr *PipelineError
	err  error
}

func requestStreamPipelineError(err error) *PipelineError {
	var streamErr *requestStreamError
	if errors.As(err, &streamErr) && streamErr.perr != nil {
		return streamErr.perr
	}

	return &PipelineError{Code: TransportUnavailable}
}

func requestStreamPipelineErrorOrNil(err error) *PipelineError {
	if err == nil {
		return nil
	}

	return requestStreamPipelineError(err)
}

func (e *requestStreamError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}

	return "request stream error"
}
