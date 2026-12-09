package control

import (
	"encoding/base64"
	"time"
)

func (d *DefaultRequestDispatcher) withTiming(perr *PipelineError, routingMs, assignmentMs int64, started time.Time) *PipelineError {
	perr.RoutingMs = routingMs
	perr.AssignmentMs = assignmentMs
	perr.TotalMs = millisSince(started, time.Now())

	return perr
}

func successFromDispatch(requestID string, result dispatchResult, routingMs, assignmentMs, totalMs int64) SuccessResponse {
	return SuccessResponse{
		RequestID: requestID,
		Status:    int(result.status),
		Headers:   headersFromProto(result.headers),
		Body:      responseBodyFromDispatch(result),
		Timing: RequestTiming{
			RoutingMs:    routingMs,
			AssignmentMs: assignmentMs,
			EgressMs:     result.egressMs,
			TotalMs:      totalMs,
		},
		ResponseSizeBytes:          result.size,
		SelectedFingerprintProfile: result.selectedFingerprintProfile,
		ExecutedFingerprintProfile: result.executedFingerprintProfile,
	}
}

func responseBodyFromDispatch(result dispatchResult) ResponseBody {
	if result.responseReceiptID != "" {
		return ResponseBody{Mode: BodyModeReceipt, ReceiptID: result.responseReceiptID, SizeBytes: result.size, SHA256Hex: result.responseReceiptSHA256}
	}

	return ResponseBody{
		Mode:       BodyModeInlineBase64,
		DataBase64: base64.StdEncoding.EncodeToString(result.body),
	}
}

func rawSuccessFromDispatch(requestID string, result dispatchResult, routingMs, assignmentMs, totalMs int64) SuccessResponse {
	return SuccessResponse{
		RequestID: requestID,
		Status:    int(result.status),
		Headers:   headersFromProto(result.headers),
		Timing: RequestTiming{
			RoutingMs:    routingMs,
			AssignmentMs: assignmentMs,
			EgressMs:     result.egressMs,
			TotalMs:      totalMs,
		},
		ResponseSizeBytes:          result.size,
		SelectedFingerprintProfile: result.selectedFingerprintProfile,
		ExecutedFingerprintProfile: result.executedFingerprintProfile,
	}
}
