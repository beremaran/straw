package control

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

const (
	receiptChecksumHeader   = "X-Straw-Part-SHA256"
	maxReceiptMetadataBytes = 64 << 10
)

type ReceiptHandler struct {
	service *receipt.Service
	auth    *Authenticator
}

var errReceiptHandlerDependencies = errors.New("receipt handler dependencies are required")

func NewReceiptHandler(service *receipt.Service, auth *Authenticator) (*ReceiptHandler, error) {
	if service == nil || auth == nil {
		return nil, errReceiptHandlerDependencies
	}

	return &ReceiptHandler{service: service, auth: auth}, nil
}

func (h *ReceiptHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/receipts", h.create)
	mux.HandleFunc("GET /api/v1/receipts/{id}", h.get)
	mux.HandleFunc("DELETE /api/v1/receipts/{id}", h.cancel)
	mux.HandleFunc("PUT /api/v1/receipts/{id}/parts/{part}", h.putPart)
	mux.HandleFunc("POST /api/v1/receipts/{id}/complete", h.complete)
	mux.HandleFunc("GET /api/v1/receipts/{id}/content", h.content)
	mux.HandleFunc("GET /api/v1/receipt-objects/{id}", h.assignedObject)
}

func (h *ReceiptHandler) response(record receipt.Record) receiptResponse {
	base := "/api/v1/receipts/" + record.ID

	out := receiptResponse{Record: record, StatusURL: base}
	if record.State == receipt.StateUploading {
		out.PartUploadTemplate = base + "/parts/{part_number}"
		out.CompleteURL = base + "/complete"
	}

	if record.Direction == receipt.DirectionResponse && (record.State == receipt.StateVerified || record.State == receipt.StateConsumed) {
		out.DownloadURL = base + "/content"
	}

	return out
}

func (h *ReceiptHandler) serviceError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError

	switch {
	case errors.Is(err, receipt.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, receipt.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, receipt.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, receipt.ErrUnauthorized):
		status = http.StatusForbidden
	}

	writeAPIError(w, status, "receipt_error", strings.TrimPrefix(fmt.Sprint(err), "receipt: "))
}
