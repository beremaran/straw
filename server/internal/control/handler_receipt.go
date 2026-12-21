package control

import (
	"context"
	"log/slog"
	"math"
	"net/http"

	"github.com/beremaran/straw/server/internal/config"
)

func (h *RequestHandler) prepareReceipt(ctx context.Context, requestID string, request *ValidatedRequest) *PipelineError {
	if request.ResponseBodyMode == BodyModeReceipt && h.receipts == nil {
		return &PipelineError{Code: BodyRefUnavailable, Message: "response receipts are not enabled"}
	}

	if request.BodyReceiptID == "" {
		return nil
	}

	if h.receipts == nil {
		return &PipelineError{Code: BodyRefUnavailable}
	}

	bodyRef, err := h.receipts.PrepareRequest(ctx, config.DefaultDeploymentID, request.BodyReceiptID, requestID)
	if err != nil {
		return &PipelineError{Code: BodyRefUnavailable}
	}

	expectedSize := bodyRef.GetExpectedSizeBytes()
	if expectedSize > math.MaxInt64 {
		return &PipelineError{Code: BodyRefUnavailable}
	}

	request.BodyRef = bodyRef
	request.BodySizeBytes = int64(expectedSize)

	return nil
}

func (h *RequestHandler) finishReceipt(ctx context.Context, requestID string, request *ValidatedRequest, consumed bool) {
	if request.BodyReceiptID == "" || h.receipts == nil {
		return
	}

	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), receiptFinishTimeout)
	defer cancel()

	if err := h.receipts.FinishRequest(finishCtx, config.DefaultDeploymentID, request.BodyReceiptID, requestID, consumed); err != nil {
		slog.Warn("finish request receipt failed", "request_id", requestID, "error", err)
	}
}

func (h *RequestHandler) authenticate(r *http.Request) (Identity, error) {
	return h.authenticator.AuthenticateScoped(r.Header.Get("Authorization"), ScopeDeployment)
}

func (h *RequestHandler) effectiveMaxTimeout() uint64 {
	maxTimeout := h.configCache.maxTimeout()
	if maxTimeout == 0 || maxTimeout > h.maxTimeoutMs {
		return h.maxTimeoutMs
	}

	return maxTimeout
}
