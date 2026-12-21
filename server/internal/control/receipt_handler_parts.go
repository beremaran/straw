package control

import (
	"io"
	"net/http"
	"strconv"

	"github.com/beremaran/straw/server/internal/config"
)

func (h *ReceiptHandler) putPart(w http.ResponseWriter, r *http.Request) {
	deployment, ok := h.deployment(w, r)
	if !ok {
		return
	}

	part, err := strconv.Atoi(r.PathValue("part"))
	if err != nil || r.ContentLength < 0 {
		writeAPIError(w, http.StatusBadRequest, "receipt_error", "part number and Content-Length are required")

		return
	}

	record, err := h.service.PutPart(r.Context(), deployment, r.PathValue("id"), part, r.Body, r.ContentLength, r.Header.Get(receiptChecksumHeader))
	if err != nil {
		h.serviceError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, h.response(record))
}

func (h *ReceiptHandler) content(w http.ResponseWriter, r *http.Request) {
	deployment, ok := h.deployment(w, r)
	if !ok {
		return
	}

	body, record, err := h.service.OpenResponse(r.Context(), deployment, r.PathValue("id"))
	if err != nil {
		h.serviceError(w, err)

		return
	}
	defer func() { _ = body.Close() }()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(record.SizeBytes, 10))
	w.Header().Set("X-Straw-SHA256", record.SHA256Hex)
	_, _ = io.Copy(w, body)
}

func (h *ReceiptHandler) assignedObject(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	body, record, err := h.service.OpenAssigned(r.Context(), r.PathValue("id"), q.Get("deployment_id"), q.Get("request_id"), q.Get("expires"), q.Get("signature"))
	if err != nil {
		writeAPIError(w, http.StatusForbidden, "receipt_error", "assignment reference is invalid or expired")

		return
	}
	defer func() { _ = body.Close() }()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(record.SizeBytes, 10))
	_, _ = io.Copy(w, body)
}

func (h *ReceiptHandler) deployment(w http.ResponseWriter, r *http.Request) (string, bool) {
	_, err := h.auth.AuthenticateScoped(r.Header.Get("Authorization"), ScopeDeployment)
	if err != nil {
		writeAPIError(w, http.StatusUnauthorized, "receipt_error", "invalid deployment token")

		return "", false
	}

	return config.DefaultDeploymentID, true
}
