package control

import (
	"context"
	"net/http"
	"strings"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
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
		routeFailure(state.dispatcher.opts.Workers, state.route.WorkerID)

		return 0, &PipelineError{Code: ProtocolError}
	}

	n, err := s.w.Write(data.GetData())
	if err != nil {
		state.cancel("client_disconnect")

		return 0, &PipelineError{Code: Cancelled}
	}

	flushRawResponse(s.w)

	return uint64FromInt(n), nil
}

func (s *rawResponseSink) onTrailers(_ *responseStreamState, trailers *strawpb.TrailersFrame) *PipelineError {
	if s.wroteHeader {
		writeRawTrailers(s.w, trailers.GetHeaders())
	}

	return nil
}

func (s *rawResponseSink) onEnd(_ *responseStreamState) *PipelineError { return nil }
func (s *rawResponseSink) committed() bool                             { return s.wroteHeader }

// sendCancel publishes a best-effort CancelFrame to the c2e subject.
// Cancellation is best-effort per docs/public/architecture.md; errors are silently
// dropped.
func writeRawResponseStart(w http.ResponseWriter, status uint32, headers []*strawpb.Header) {
	if stream, ok := w.(interface {
		WriteRawResponseStart(status uint32, headers []*strawpb.Header)
	}); ok {
		stream.WriteRawResponseStart(status, headers)

		return
	}

	connectionHeaders := responseConnectionHeaders(headers)
	for _, h := range headers {
		if !rawResponseHeaderAllowed(h.GetName(), connectionHeaders) {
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
		if !rawResponseHeaderAllowed(h.GetName(), nil) {
			continue
		}

		w.Header().Add(http.TrailerPrefix+h.GetName(), string(h.GetValue()))
	}

	flushRawResponse(w)
}

func responseConnectionHeaders(headers []*strawpb.Header) map[string]struct{} {
	out := map[string]struct{}{}

	for _, header := range headers {
		if !strings.EqualFold(header.GetName(), headerNameConnection) {
			continue
		}

		for name := range strings.SplitSeq(string(header.GetValue()), ",") {
			out[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
		}
	}

	return out
}

func rawResponseHeaderAllowed(name string, connectionHeaders map[string]struct{}) bool {
	if !isValidHTTPToken(name) || strings.HasPrefix(strings.ToLower(name), "x-straw-") {
		return false
	}

	lower := strings.ToLower(name)
	if _, ok := connectionHeaders[lower]; ok {
		return false
	}

	switch lower {
	case headerNameTransferEncoding, headerNameContentLength, headerNameConnection, headerNameProxyAuthorization,
		"keep-alive", "proxy-authenticate", "proxy-connection", "te", "trailer", "upgrade":
		return false
	default:
		return true
	}
}

func flushRawResponse(w http.ResponseWriter) {
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
