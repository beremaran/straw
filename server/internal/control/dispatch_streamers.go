package control

import (
	"context"
	"io"
	"net/http"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type responseStreamer interface {
	valid() bool
	rawTunnel() bool
	bodyReader() io.ReadCloser
	stream(ctx context.Context, dispatcher *DefaultRequestDispatcher, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, subject string, in DispatchInput, seq uint64, upload *requestBodyUpload) (dispatchResult, *PipelineError, bool)
	response(requestID string, result dispatchResult, routingMs, assignmentMs, totalMs int64) SuccessResponse
	includeResponseOnError() bool
	returnCommit(committed bool) bool
}
type bufferedStreamer struct{}

func (bufferedStreamer) valid() bool               { return true }
func (bufferedStreamer) rawTunnel() bool           { return false }
func (bufferedStreamer) bodyReader() io.ReadCloser { return nil }
func (bufferedStreamer) stream(ctx context.Context, d *DefaultRequestDispatcher, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, subject string, in DispatchInput, seq uint64, upload *requestBodyUpload) (dispatchResult, *PipelineError, bool) {
	result, perr := d.readResponse(ctx, frames, route, deadline, subject, in, seq, upload)

	return result, perr, false
}

func (bufferedStreamer) response(id string, result dispatchResult, routingMs, assignmentMs, totalMs int64) SuccessResponse {
	return successFromDispatch(id, result, routingMs, assignmentMs, totalMs)
}
func (bufferedStreamer) includeResponseOnError() bool { return false }
func (bufferedStreamer) returnCommit(bool) bool       { return false }

type rawStreamer struct{ writer http.ResponseWriter }

func (rawStreamer) valid() bool               { return true }
func (rawStreamer) rawTunnel() bool           { return false }
func (rawStreamer) bodyReader() io.ReadCloser { return nil }
func (s rawStreamer) stream(ctx context.Context, d *DefaultRequestDispatcher, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, subject string, in DispatchInput, seq uint64, upload *requestBodyUpload) (dispatchResult, *PipelineError, bool) {
	return d.streamRawResponse(ctx, frames, route, deadline, subject, in, seq, upload, s.writer)
}

func (rawStreamer) response(id string, result dispatchResult, routingMs, assignmentMs, totalMs int64) SuccessResponse {
	return rawSuccessFromDispatch(id, result, routingMs, assignmentMs, totalMs)
}
func (rawStreamer) includeResponseOnError() bool     { return true }
func (rawStreamer) returnCommit(committed bool) bool { return committed }

type tunnelStreamer struct{ rw io.ReadWriter }

func (s tunnelStreamer) valid() bool               { return s.rw != nil }
func (tunnelStreamer) rawTunnel() bool             { return true }
func (s tunnelStreamer) bodyReader() io.ReadCloser { return io.NopCloser(s.rw) }
func (s tunnelStreamer) stream(ctx context.Context, d *DefaultRequestDispatcher, frames <-chan *strawpb.StreamFrame, route RouteOutcome, deadline time.Time, subject string, in DispatchInput, seq uint64, upload *requestBodyUpload) (dispatchResult, *PipelineError, bool) {
	return d.streamTunnel(ctx, frames, route, deadline, subject, in, seq, upload, s.rw)
}

func (tunnelStreamer) response(id string, result dispatchResult, routingMs, assignmentMs, totalMs int64) SuccessResponse {
	return rawSuccessFromDispatch(id, result, routingMs, assignmentMs, totalMs)
}
func (tunnelStreamer) includeResponseOnError() bool { return true }
func (tunnelStreamer) returnCommit(bool) bool       { return false }
