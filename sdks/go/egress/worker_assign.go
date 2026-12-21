package egress

import (
	"context"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func envelopeLogAttrs(env *strawpb.Envelope, workerID string) []any {
	attrs := []any{"worker_id", workerID}
	if env.GetRequestId() != "" {
		attrs = append(attrs, "request_id", env.GetRequestId())
	}

	if env.GetTraceId() != "" {
		attrs = append(attrs, "trace_id", env.GetTraceId())
	}

	return attrs
}

func (w *Worker) handleAssign(msg *nats.Msg) {
	env, decodeErr := UnmarshalEnvelope(msg.Data)
	if decodeErr != nil {
		w.reply(msg, nil, &strawpb.AssignAck{Code: strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_ERROR})

		return
	}

	req := env.GetAssignRequest()

	code := EvaluateAssignment(req, w.snapshotCapacity())
	if code != strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED {
		slog.Warn("assignment rejected", append(envelopeLogAttrs(env, w.id.WorkerID), "ack_code", code.String())...)
		w.reply(msg, env, &strawpb.AssignAck{Code: code})

		return
	}

	slog.Info("assignment accepted", envelopeLogAttrs(env, w.id.WorkerID)...)

	requestID := env.GetRequestId()

	reqCtx, cancel := requestContext(env.GetDeadlineUnixMs())
	e2cSubject, c2eSub, frames, ok := w.prepareRequestStream(reqCtx, cancel, env)

	if !ok {
		cancel()
		w.reply(msg, env, &strawpb.AssignAck{Code: strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_ERROR})

		return
	}

	w.reserve(requestID, cancel)
	w.reply(msg, env, &strawpb.AssignAck{Code: strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED})

	w.wg.Go(func() {
		defer func() { _ = c2eSub.Unsubscribe() }()
		defer w.release(requestID)

		w.runDecodedRequest(reqCtx, cancel, req, env, frames, e2cSubject)
	})
}

func (w *Worker) prepareRequestStream(ctx context.Context, cancel context.CancelFunc, env *strawpb.Envelope) (string, *nats.Subscription, chan *strawpb.StreamFrame, bool) {
	requestID := env.GetRequestId()

	c2eSubject, err := StreamSubject(requestID, w.id.WorkerID, w.sessionID, DirectionControlToExecutor)
	if err != nil {
		return "", nil, nil, false
	}

	e2cSubject, err := StreamSubject(requestID, w.id.WorkerID, w.sessionID, DirectionExecutorToControl)
	if err != nil {
		return "", nil, nil, false
	}

	frames := make(chan *strawpb.StreamFrame, streamFrameChannelBuffer)

	c2eSub, err := w.conn.Subscribe(c2eSubject, func(m *nats.Msg) {
		select {
		case frames <- egressproto.DecodeStreamFrame(m.Data, env.GetAttempt()):
		case <-ctx.Done():
		}
	})
	if err != nil {
		return "", nil, nil, false
	}

	err = w.conn.Flush()
	if err != nil {
		cancel()

		_ = c2eSub.Unsubscribe()

		return "", nil, nil, false
	}

	return e2cSubject, c2eSub, frames, true
}

func (w *Worker) snapshotCapacity() Capacity {
	w.mu.Lock()
	defer w.mu.Unlock()

	return Capacity{Draining: w.draining, ActiveRequests: w.active, MaxConcurrency: w.maxConcurrency, SupportedModes: w.supportedModes}
}

func (w *Worker) reserve(requestID string, cancel context.CancelFunc) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.active++
	w.cancels[requestID] = cancel
}

func (w *Worker) release(requestID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.active--
	delete(w.cancels, requestID)
}

func requestContext(deadlineUnixMs int64) (context.Context, context.CancelFunc) {
	if deadlineUnixMs <= 0 {
		return context.WithCancel(context.Background())
	}

	return context.WithDeadline(context.Background(), time.UnixMilli(deadlineUnixMs))
}
