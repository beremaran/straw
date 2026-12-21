package control

import (
	"context"
	"net/http"
	"strings"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
	"github.com/beremaran/straw/server/internal/netpolicy"
)

func (d *DefaultRequestDispatcher) streamRawResponse(ctx context.Context, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, c2eSubject string, in DispatchInput, c2eSeq uint64, upload *requestBodyUpload, w http.ResponseWriter) (dispatchResult, *PipelineError, bool) {
	state := newResponseStreamState(d, route, deadline, c2eSubject, in, c2eSeq, upload)
	state.validateFingerprint = true
	state.result = dispatchResult{status: http.StatusOK, selectedFingerprintProfile: selectedFingerprintForRequest(in.Request)}
	sink := rawResponseSink{w: w}
	state.sink = &sink

	defer closeUploadGate(upload)

	committed, perr := state.run(ctx, frames)

	return state.result, perr, committed
}

type rawResponseSink struct {
	w           http.ResponseWriter
	wroteHeader bool
}

func (s *rawResponseSink) onStart(state *responseStreamState, _ *strawpb.ResponseStart) *PipelineError {
	writeRawResponseStart(s.w, state.result.status, state.result.headers)
	s.wroteHeader = true

	return nil
}

func (s *rawResponseSink) onData(state *responseStreamState, data *strawpb.DataFrame) (uint64, *PipelineError) {
	if !s.wroteHeader {
		state.dispatcher.opts.Workers.RecordFailure(state.route.WorkerID)

		return 0, &PipelineError{Code: ProtocolError}
	}

	n, err := s.w.Write(data.GetData())
	if err != nil {
		state.cancel("client_disconnect")

		return 0, &PipelineError{Code: Cancelled}
	}

	flushRawResponse(s.w)

	return egressproto.Uint64FromInt(n), nil
}

func (s *rawResponseSink) onTrailers(_ *responseStreamState, trailers *strawpb.TrailersFrame) *PipelineError {
	if s.wroteHeader {
		writeRawTrailers(s.w, trailers.GetHeaders())
	}

	return nil
}

func (s *rawResponseSink) onEnd(_ *responseStreamState) *PipelineError { return nil }
func (s *rawResponseSink) committed() bool                             { return s.wroteHeader }

func writeRawResponseStart(w http.ResponseWriter, status uint32, headers []*strawpb.Header) {
	if stream, ok := w.(interface {
		WriteRawResponseStart(status uint32, headers []*strawpb.Header)
	}); ok {
		stream.WriteRawResponseStart(status, headers)

		return
	}

	var connectionValues []string

	for _, header := range headers {
		if strings.EqualFold(header.GetName(), headerNameConnection) {
			connectionValues = append(connectionValues, string(header.GetValue()))
		}
	}

	connectionHeaders := netpolicy.ConnectionHeaderNames(connectionValues)
	for _, h := range headers {
		if !netpolicy.HeaderAllowed(h.GetName(), netpolicy.HeaderRawResponse, connectionHeaders) {
			continue
		}

		w.Header().Add(h.GetName(), string(h.GetValue()))
	}

	w.WriteHeader(int(status))
	flushRawResponse(w)
}

func writeRawTrailers(w http.ResponseWriter, trailers []*strawpb.Header) {
	if stream, ok := w.(interface {
		WriteRawTrailers(headers []*strawpb.Header)
	}); ok {
		stream.WriteRawTrailers(trailers)

		return
	}

	for _, h := range trailers {
		if !netpolicy.HeaderAllowed(h.GetName(), netpolicy.HeaderRawResponse, nil) {
			continue
		}

		w.Header().Add(http.TrailerPrefix+h.GetName(), string(h.GetValue()))
	}

	flushRawResponse(w)
}

func flushRawResponse(w http.ResponseWriter) {
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
