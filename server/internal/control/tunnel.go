package control

import (
	"context"
	"io"
	"net/http"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func (d *DefaultRequestDispatcher) streamTunnel(ctx context.Context, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, c2eSubject string, in DispatchInput, c2eSeq uint64, upload *requestBodyUpload, rw io.Writer) (dispatchResult, *PipelineError, bool) {
	state := newResponseStreamState(d, route, deadline, c2eSubject, in, c2eSeq, upload)
	state.useUploadCancel = true
	sink := tunnelResponseSink{rw: rw}
	state.sink = &sink

	defer closeUploadGate(upload)

	committed, perr := state.run(ctx, frames)

	return state.result, perr, committed
}

type tunnelResponseSink struct {
	rw          io.Writer
	established bool
}

func (s *tunnelResponseSink) onStart(state *responseStreamState, start *strawpb.ResponseStart) *PipelineError {
	if s.established || start.GetStatus() != http.StatusOK {
		return &PipelineError{Code: ProtocolError}
	}

	_, err := io.WriteString(s.rw, "HTTP/1.1 200 Connection Established\r\n\r\n")
	if err != nil {
		return &PipelineError{Code: Cancelled}
	}

	s.established = true
	state.result.status = http.StatusOK

	return nil
}

func (s *tunnelResponseSink) onData(state *responseStreamState, data *strawpb.DataFrame) (uint64, *PipelineError) {
	if !s.established {
		return 0, &PipelineError{Code: ProtocolError}
	}

	n, err := s.rw.Write(data.GetData())
	if err != nil || n != len(data.GetData()) {
		state.cancel("client_disconnect")

		return 0, &PipelineError{Code: Cancelled}
	}

	return egressproto.Uint64FromInt(n), nil
}

func (s *tunnelResponseSink) onTrailers(state *responseStreamState, _ *strawpb.TrailersFrame) *PipelineError {
	state.dispatcher.opts.Workers.RecordFailure(state.route.WorkerID)

	return &PipelineError{Code: ProtocolError}
}

func (s *tunnelResponseSink) onEnd(_ *responseStreamState) *PipelineError {
	if !s.established {
		return &PipelineError{Code: ProtocolError}
	}

	return nil
}

func (s *tunnelResponseSink) committed() bool { return s.established }
