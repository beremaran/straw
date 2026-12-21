package control

import (
	"context"
	"log/slog"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/logging"
)

type attemptOutcome struct {
	result       dispatchResult
	assignmentMs int64
	perr         *PipelineError
	committed    bool
	route        RouteOutcome
}
type attemptStream struct {
	c2eSubject string
	frames     <-chan *strawpb.StreamFrame
}

func (d *DefaultRequestDispatcher) executeAttemptOrFallback(ctx context.Context, in DispatchInput, route RouteOutcome, snapshot *cachedSnapshot, deadline time.Time, streamer responseStreamer) attemptOutcome {
	execution, perr := d.resolveRouteExecution(in, snapshot, route, streamer.rawTunnel())
	if perr != nil {
		if perr.Code == DestinationDenied {
			logging.WithIDs(slog.Default(), in.RequestID, in.TraceID).Warn("destination denied", "worker_id", route.WorkerID, "target_host", in.Request.URL.Hostname())
		}

		return attemptOutcome{perr: perr, route: route}
	}

	outcome := d.executeAttempt(ctx, in, route, execution, deadline, streamer)
	if outcome.perr == nil || outcome.committed || !canFallbackBeforeRequestStart(outcome.perr.Code) {
		return outcome
	}

	d.opts.Workers.RecordFailure(outcome.route.WorkerID)

	fallback := d.routeWithWorkers(ctx, in, snapshot, excludeWorkers{base: d.opts.Workers, workerID: outcome.route.WorkerID})
	if !fallback.OK {
		return outcome
	}

	fallbackExecution, perr := d.resolveRouteExecution(in, snapshot, fallback, streamer.rawTunnel())
	if perr != nil {
		outcome.perr = perr
		outcome.route = fallback

		return outcome
	}

	fallbackOutcome := d.executeAttempt(ctx, in, fallback, fallbackExecution, deadline, streamer)
	fallbackOutcome.assignmentMs += outcome.assignmentMs

	return fallbackOutcome
}

type excludeWorkers struct {
	base     CandidateSource
	workerID string
}

func (e excludeWorkers) RecordFailure(workerID string) {
	e.base.RecordFailure(workerID)
}

func (e excludeWorkers) CandidatesForPool(poolID string) []PoolCandidate {
	candidates := e.base.CandidatesForPool(poolID)

	out := make([]PoolCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.WorkerID != e.workerID {
			out = append(out, candidate)
		}
	}

	return out
}
