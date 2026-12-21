package control

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/beremaran/straw/server/internal/logging"
)

func (d *DefaultRequestDispatcher) Dispatch(ctx context.Context, in DispatchInput) (SuccessResponse, *PipelineError) {
	resp, perr, _ := d.dispatchMeasured(ctx, in, bufferedStreamer{})

	return resp, perr
}

func (d *DefaultRequestDispatcher) DispatchRaw(ctx context.Context, in DispatchInput, w http.ResponseWriter) (SuccessResponse, *PipelineError, bool) {
	resp, perr, wroteHeader := d.dispatchMeasured(ctx, in, rawStreamer{writer: w})

	return resp, perr, wroteHeader
}

func (d *DefaultRequestDispatcher) DispatchTunnel(ctx context.Context, in DispatchInput, rw io.ReadWriter) (SuccessResponse, *PipelineError) {
	resp, perr, _ := d.dispatchMeasured(ctx, in, tunnelStreamer{rw: rw})

	return resp, perr
}

func (d *DefaultRequestDispatcher) dispatchMeasured(ctx context.Context, in DispatchInput, streamer responseStreamer) (SuccessResponse, *PipelineError, bool) {
	started := time.Now()

	d.opts.Metrics.IncActiveRequests()
	defer d.opts.Metrics.DecActiveRequests()

	resp, perr, committed := d.dispatch(ctx, in, streamer, started)

	var code ErrorCode
	if perr != nil {
		code = perr.Code
	}

	duration := time.Since(started)
	d.opts.Metrics.ObserveRequest(errorCodeLabel(code), duration)

	log := logging.WithIDs(slog.Default(), in.RequestID, in.TraceID)
	switch {
	case perr != nil:
		log.Warn("request dispatch failed", "error_code", errorCodeLabel(code), "duration", duration)
	case resp.Status > 0:
		log.Info("request dispatched", "status", resp.Status, "duration", duration)
	default:
		log.Info("request dispatched", "duration", duration)
	}

	return resp, perr, streamer.returnCommit(committed)
}

func (d *DefaultRequestDispatcher) dispatch(ctx context.Context, in DispatchInput, streamer responseStreamer, started time.Time) (SuccessResponse, *PipelineError, bool) {
	if in.Request == nil || !streamer.valid() {
		return SuccessResponse{}, d.withTiming(&PipelineError{Code: ControlInternalError}, 0, 0, started), false
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	d.opts.InFlight.Register(ctx, in.RequestID, cancel)
	defer d.opts.InFlight.Deregister(ctx, in.RequestID)

	snapshot := d.opts.ConfigCache.load()
	if snapshot == nil {
		return SuccessResponse{}, d.withTiming(&PipelineError{Code: ControlInternalError}, 0, 0, started), false
	}

	routeStart := time.Now()
	route := d.route(ctx, in, snapshot, d.opts.Workers)
	routeEnd := time.Now()
	routingMs := millisSince(routeStart, routeEnd)
	d.opts.Metrics.ObserveRouting(routeEnd.Sub(routeStart))

	if !route.OK {
		logging.WithIDs(slog.Default(), in.RequestID, in.TraceID).Warn("routing failed", "error_code", errorCodeLabel(route.ErrorCode), "routing_ms", routingMs)

		return SuccessResponse{}, d.withTiming(routeError(route.ErrorCode), routingMs, 0, started), false
	}

	deadline := d.deadline(in.Request, snapshot)
	if bodyReader := streamer.bodyReader(); bodyReader != nil {
		in.Request.BodyReader = bodyReader
	}

	outcome := d.executeAttemptOrFallback(ctx, in, route, snapshot, deadline, streamer)
	if outcome.perr != nil {
		outcome.perr = d.withTiming(outcome.perr, routingMs, outcome.assignmentMs, started)
		outcome.perr.EgressMs = outcome.result.egressMs
		setProfileFields(outcome.perr, outcome.result)

		if !streamer.includeResponseOnError() {
			return SuccessResponse{}, outcome.perr, outcome.committed
		}
	}

	resp := streamer.response(in.RequestID, outcome.result, routingMs, outcome.assignmentMs, millisSince(started, time.Now()))

	return resp, outcome.perr, outcome.committed
}

func setProfileFields(perr *PipelineError, result dispatchResult) {
	perr.SelectedFingerprintProfile = result.selectedFingerprintProfile
	perr.ExecutedFingerprintProfile = result.executedFingerprintProfile
}
