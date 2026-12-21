package control

import (
	"context"
	"log/slog"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/receipt"
)

func (d *DefaultRequestDispatcher) commitResponseReceipt(ctx context.Context, result dispatchResult, upload *receipt.ResponseUpload) (dispatchResult, *PipelineError) {
	if upload == nil {
		return result, nil
	}

	record, err := upload.Commit(ctx)
	if err != nil {
		return result, &PipelineError{Code: ControlInternalError}
	}

	if record.SizeBytes < 0 {
		return result, &PipelineError{Code: ControlInternalError}
	}

	result.responseReceiptID = record.ID
	result.responseReceiptSHA256 = record.SHA256Hex
	result.size = uint64(record.SizeBytes)
	result.responseUpload = nil

	return result, nil
}

func (d *DefaultRequestDispatcher) sendCancel(c2eSubject string, in DispatchInput, deadline time.Time, seq uint64, reason string) {
	if err := d.publishFrame(c2eSubject, in, deadline, &strawpb.StreamFrame{
		StreamSeq: seq,
		Payload:   &strawpb.StreamFrame_Cancel{Cancel: &strawpb.CancelFrame{Reason: reason}},
	}); err != nil {
		slog.Warn("publish cancel frame failed", "request_id", in.RequestID, "error", err)
	}
}

func (d *DefaultRequestDispatcher) sendDownloadCredit(c2eSubject string, in DispatchInput, deadline time.Time, seq, bytes uint64) uint64 {
	if bytes == 0 {
		return seq
	}

	if err := d.publishFrame(c2eSubject, in, deadline, &strawpb.StreamFrame{
		StreamSeq: seq,
		Payload:   &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: bytes}},
	}); err != nil {
		slog.Warn("publish download credit frame failed", "request_id", in.RequestID, "error", err)
	}
	if err := d.opts.NATS.Flush(); err != nil {
		slog.Warn("flush download credit failed", "request_id", in.RequestID, "error", err)
	}

	return seq + 1
}

func (d *DefaultRequestDispatcher) initialDownloadCredit() uint64 {
	return min(defaultInitialStreamCredit, defaultMaxInflightStreamBytes)
}

func (d *DefaultRequestDispatcher) validateRouteResponseFrame(route RouteOutcome, frame *strawpb.StreamFrame, outboundStarted, responseStarted *bool) *PipelineError {
	switch payload := frame.GetPayload().(type) {
	case *strawpb.StreamFrame_OutboundStart:
		return d.validateOutboundStartFrame(route, payload.OutboundStart, outboundStarted)
	case *strawpb.StreamFrame_ResponseStart:
		return d.validateResponseStart(route, outboundStarted, responseStarted)
	case *strawpb.StreamFrame_Data:
		return d.validateResponseDataFrame(route, responseStarted)
	case *strawpb.StreamFrame_End:
		return d.validateResponseEndFrame(route, outboundStarted, responseStarted)
	default:
		return nil
	}
}

func (d *DefaultRequestDispatcher) validateOutboundStartFrame(route RouteOutcome, frame *strawpb.OutboundStartFrame, outboundStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && *outboundStarted {
		return d.routeProtocolFailure(route, "duplicate outbound start frame")
	}

	if frame.GetUpstreamProxyId() != route.UpstreamProxyID {
		return d.routeProtocolFailure(route, "executed upstream proxy did not match selected route")
	}

	*outboundStarted = true

	return nil
}

func (d *DefaultRequestDispatcher) validateResponseStart(route RouteOutcome, outboundStarted, responseStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && !*outboundStarted {
		return d.routeProtocolFailure(route, "response started before outbound start")
	}

	if route.ProtocolMinor >= upstreamProxyProtocolMinor && *responseStarted {
		return d.routeProtocolFailure(route, "duplicate response start frame")
	}

	*responseStarted = true

	return nil
}

func (d *DefaultRequestDispatcher) validateResponseDataFrame(route RouteOutcome, responseStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && !*responseStarted {
		return d.routeProtocolFailure(route, "response data arrived before response start")
	}

	return nil
}

func (d *DefaultRequestDispatcher) validateResponseEndFrame(route RouteOutcome, outboundStarted, responseStarted *bool) *PipelineError {
	if route.ProtocolMinor >= upstreamProxyProtocolMinor && (!*outboundStarted || !*responseStarted) {
		return d.routeProtocolFailure(route, "successful end arrived before response start")
	}

	return nil
}
