package control

import (
	"net/http"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/receipt"
)

type createReceiptRequest struct {
	Direction      string `json:"direction"`
	SizeBytes      int64  `json:"size_bytes"`
	SHA256Hex      string `json:"sha256_hex"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}
type receiptResponse struct {
	receipt.Record
	StatusURL          string `json:"status_url"`
	PartUploadTemplate string `json:"part_upload_template,omitempty"`
	CompleteURL        string `json:"complete_url,omitempty"`
	DownloadURL        string `json:"download_url,omitempty"`
}

func (h *ReceiptHandler) create(w http.ResponseWriter, r *http.Request) {
	deployment, ok := h.deployment(w, r)
	if !ok {
		return
	}

	var input createReceiptRequest

	err := decodeStrict(http.MaxBytesReader(w, r.Body, maxReceiptMetadataBytes), &input)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "receipt_error", "invalid receipt request")

		return
	}

	direction, err := receipt.ParseDirection(input.Direction)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "receipt_error", "invalid receipt request")

		return
	}

	record, err := h.service.Create(r.Context(), deployment, receipt.CreateInput{Direction: direction, SizeBytes: input.SizeBytes, SHA256Hex: input.SHA256Hex, IdempotencyKey: input.IdempotencyKey})
	if err != nil {
		h.serviceError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, h.response(record))
}

func (h *ReceiptHandler) get(w http.ResponseWriter, r *http.Request) {
	deployment, ok := h.deployment(w, r)
	if !ok {
		return
	}

	record, err := h.service.Get(r.Context(), deployment, r.PathValue("id"))
	if err != nil {
		h.serviceError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, h.response(record))
}

func (h *ReceiptHandler) cancel(w http.ResponseWriter, r *http.Request) {
	deployment, ok := h.deployment(w, r)
	if !ok {
		return
	}

	record, err := h.service.Cancel(r.Context(), deployment, r.PathValue("id"))
	if err != nil {
		h.serviceError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, h.response(record))
}

func (h *ReceiptHandler) complete(w http.ResponseWriter, r *http.Request) {
	deployment, ok := h.deployment(w, r)
	if !ok {
		return
	}

	record, err := h.service.Complete(r.Context(), deployment, r.PathValue("id"))
	if err != nil {
		h.serviceError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, h.response(record))
}
