package control

import (
	_ "embed"
	"net/http"
)

func (h *AdminHandler) rollout(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	writeJSON(w, http.StatusOK, h.service.Rollout())
}

func (h *AdminHandler) workers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{adminItemsKey: h.service.workers.Workers()})
}

func (h *AdminHandler) workerAction(w http.ResponseWriter, r *http.Request) {
	identity, ok := h.authorized(w, r)
	if !ok {
		return
	}

	revision, ok := expectedRevision(w, r)
	if !ok {
		return
	}

	action, err := ParseWorkerAction(r.PathValue("action"))
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, ErrorRegistry[InvalidRequest].Code, err.Error())

		return
	}

	record, err := h.service.SetWorker(revision, r.PathValue("worker_id"), action, identity.APIKeyID)
	writeMutation(w, record, err)
}

func (h *AdminHandler) requests(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{adminItemsKey: h.service.inflight.Requests(r.Context())})
}

func (h *AdminHandler) cancelRequest(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	if !h.service.inflight.Cancel(r.Context(), r.PathValue("request_id")) {
		writeAPIError(w, http.StatusNotFound, "request_not_found", "request_not_found")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
