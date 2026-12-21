package control

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

type receiptPreparerStub struct {
	expectedSizeBytes uint64
	finished          bool
	consumed          bool
}

func (s *receiptPreparerStub) PrepareRequest(context.Context, string, string, string) (*strawpb.BodyRefFrame, error) {
	return &strawpb.BodyRefFrame{ExpectedSizeBytes: s.expectedSizeBytes, Sha256Hex: strings.Repeat("a", 64)}, nil
}

func (s *receiptPreparerStub) FinishRequest(_ context.Context, _, _, _ string, consumed bool) error {
	s.finished = true
	s.consumed = consumed

	return nil
}

type receiptDispatcherStub struct{ sawRef bool }

func (s *receiptDispatcherStub) Dispatch(_ context.Context, in DispatchInput) (SuccessResponse, *PipelineError) {
	s.sawRef = in.Request.BodyRef != nil && in.Request.BodySizeBytes == 9

	return SuccessResponse{RequestID: in.RequestID, Status: 200, Body: ResponseBody{Mode: "inline_base64"}}, nil
}

func TestRequestHandlerPreparesAndConsumesReceipt(t *testing.T) {
	t.Parallel()
	preparer := &receiptPreparerStub{expectedSizeBytes: 9}
	dispatcher := &receiptDispatcherStub{}
	handler := testRequestHandler(t, 4, 5000, mustDeploymentAuthenticator(t, "secret"), dispatcher, NewConfigCache(config.NewSnapshot(1)), preparer)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/requests", strings.NewReader(`{"method":"POST","url":"https://example.com","body":{"mode":"receipt","receipt_id":"rcpt_1"}}`))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !dispatcher.sawRef || !preparer.finished || !preparer.consumed {
		t.Fatalf("status=%d saw_ref=%v finished=%v consumed=%v body=%s", rec.Code, dispatcher.sawRef, preparer.finished, preparer.consumed, rec.Body.String())
	}
}

func TestRequestHandlerReceiptSizeRange(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name      string
		size      uint64
		wantSize  int64
		wantError bool
	}{
		{name: "largest signed size", size: math.MaxInt64, wantSize: math.MaxInt64},
		{name: "too large for signed size", size: uint64(math.MaxInt64) + 1, wantError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := &ValidatedRequest{BodyReceiptID: "rcpt_1"}
			handler := testRequestHandler(t, 4, 5000, mustDeploymentAuthenticator(t, "secret"), &receiptDispatcherStub{}, NewConfigCache(config.NewSnapshot(1)), &receiptPreparerStub{expectedSizeBytes: tt.size})

			pipelineError := handler.prepareReceipt(context.Background(), "req_1", request)
			if tt.wantError {
				if pipelineError == nil || pipelineError.Code != BodyRefUnavailable || request.BodyRef != nil {
					t.Fatalf("prepareReceipt() = (%+v, body ref %v), want unavailable without a body ref", pipelineError, request.BodyRef)
				}

				return
			}
			if pipelineError != nil || request.BodySizeBytes != tt.wantSize || request.BodyRef == nil {
				t.Fatalf("prepareReceipt() = (%+v, size %d, body ref %v), want size %d and a body ref", pipelineError, request.BodySizeBytes, request.BodyRef, tt.wantSize)
			}
		})
	}
}
