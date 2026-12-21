package egress

import (
	"context"
	"log/slog"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func (w *Worker) runDecodedRequest(ctx context.Context, cancel context.CancelFunc, req *strawpb.AssignRequest, env *strawpb.Envelope, frames <-chan *strawpb.StreamFrame, e2cSubject string) {
	defer cancel()

	validator := NewStreamValidatorWithOptions(StreamValidatorOptions{
		InitialCredit: req.GetInitialUploadCreditBytes(),
		IdleTimeout:   FrameIdleTimeout,
		AllowBodyRef:  w.bodyRefs != nil,
	})

	start, body, failure, ok := w.readRequestBody(ctx, validator, frames, req.GetExpectedUploadBytes(), env.GetDeploymentId(), env.GetRequestId())
	if !ok {
		return
	}

	if failure != nil {
		slog.Warn("egress request failed before execution", append(envelopeLogAttrs(env, w.id.WorkerID), "error_code", failure.GetCode().String(), "fact", failure.GetFact())...)
		w.publish(e2cSubject, env, []*strawpb.StreamFrame{egressproto.ErrorFrame(1, failure)})

		return
	}

	if req.GetMode() != strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP {
		if req.GetMode() == strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL && w.tunnels != nil {
			w.runRawTunnel(ctx, cancel, req, env, start, frames, validator, e2cSubject)

			return
		}

		w.publish(e2cSubject, env, []*strawpb.StreamFrame{egressproto.ErrorFrame(1, &strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_INGRESS_MODE, Fact: "unsupported_request_mode"})})

		return
	}

	resultCh, downloadCredit := w.startDecodedExecution(ctx, req, env, start, body, e2cSubject)

	result, canceled, reason := waitForResult(resultCh, frames, validator, cancel, downloadCredit)
	if canceled {
		result = applyCancellation(result, reason)
	}

	if errFrame := terminalErrorFrame(result); errFrame != nil {
		slog.Warn("egress execution failed", append(envelopeLogAttrs(env, w.id.WorkerID), "error_code", errFrame.GetCode().String(), "fact", errFrame.GetFact())...)
	}

	w.publish(e2cSubject, env, result)
}

func terminalErrorFrame(frames []*strawpb.StreamFrame) *strawpb.ErrorFrame {
	if len(frames) == 0 {
		return nil
	}

	return frames[len(frames)-1].GetError()
}

func (w *Worker) startDecodedExecution(ctx context.Context, req *strawpb.AssignRequest, env *strawpb.Envelope, start *strawpb.RequestStart, body []byte, e2cSubject string) (<-chan []*strawpb.StreamFrame, *egressproto.CreditGate) {
	resultCh := make(chan []*strawpb.StreamFrame, 1)
	downloadCredit := egressproto.NewCreditGate(req.GetInitialDownloadCreditBytes())

	go func() {
		seq := uint64(0)

		send := func(frame *strawpb.StreamFrame) {
			seq = w.publishResponseProgress(ctx, e2cSubject, env, downloadCredit, seq, frame)
		}

		if exec, ok := w.executor.(DeploymentExecutor); ok {
			resultCh <- exec.ExecuteWithDeployment(ctx, env.GetDeploymentId(), start, body, env.GetAttempt(), send)

			return
		}

		resultCh <- w.executor.Execute(ctx, start, body, env.GetAttempt(), send)
	}()

	return resultCh, downloadCredit
}

func (w *Worker) publishResponseProgress(ctx context.Context, subject string, env *strawpb.Envelope, credit *egressproto.CreditGate, seq uint64, frame *strawpb.StreamFrame) uint64 {
	if data := frame.GetData(); data != nil {
		return w.publishResponseData(ctx, subject, env, credit, seq, data)
	}

	seq++
	frame.StreamSeq = seq
	w.publish(subject, env, []*strawpb.StreamFrame{frame})

	return seq
}

func (w *Worker) publishResponseData(ctx context.Context, subject string, env *strawpb.Envelope, credit *egressproto.CreditGate, seq uint64, data *strawpb.DataFrame) uint64 {
	offset := data.GetOffset()
	remaining := data.GetData()

	for len(remaining) > 0 {
		n, ok := credit.TakeAvailable(ctx, min(len(remaining), ResponseFrameDataBytes))
		if !ok {
			return seq
		}

		seq++
		chunk := remaining[:n]
		w.publish(subject, env, []*strawpb.StreamFrame{{
			StreamSeq: seq,
			Payload:   &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: append([]byte(nil), chunk...)}},
		}})
		offset += uint64(len(chunk))
		remaining = remaining[n:]
	}

	return seq
}

func (w *Worker) runRawTunnel(ctx context.Context, cancel context.CancelFunc, req *strawpb.AssignRequest, env *strawpb.Envelope, start *strawpb.RequestStart, frames <-chan *strawpb.StreamFrame, validator *StreamValidator, e2cSubject string) {
	defer cancel()

	conn, target, failure := w.tunnels.OpenTunnel(ctx, start)
	builder := egressproto.NewFrameBuilder()

	if failure != nil {
		w.publish(e2cSubject, env, []*strawpb.StreamFrame{builder.OutboundStart(target.Host, target.Port, "", target.UpstreamProxyID), builder.Error(failure)})

		return
	}

	defer func() { _ = conn.Close() }()

	stream := rawTunnelStream{
		worker:    w,
		env:       env,
		subject:   e2cSubject,
		conn:      conn,
		builder:   builder,
		validator: validator,
		credit:    egressproto.NewCreditGate(req.GetInitialDownloadCreditBytes()),
	}
	stream.publish(builder.OutboundStart(target.Host, target.Port, "", target.UpstreamProxyID), builder.ResponseStart(egressproto.RawTunnelEstablishedStatus, nil))
	stream.run(ctx, frames)
}
