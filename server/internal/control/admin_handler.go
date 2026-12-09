package control

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

const adminItemsKey = "items"

type AdminHandler struct {
	service *AdminService
	auth    *Authenticator
}

func NewAdminHandler(service *AdminService, auth *Authenticator) *AdminHandler {
	return &AdminHandler{service: service, auth: auth}
}

func (h *AdminHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/", h.dashboard)
	mux.HandleFunc("GET /api/v1/admin/config", h.getConfig)
	mux.HandleFunc("PUT /api/v1/admin/config", h.putConfig)
	mux.HandleFunc("GET /api/v1/admin/config/history", h.history)
	mux.HandleFunc("POST /api/v1/admin/config/rollback", h.rollback)
	mux.HandleFunc("GET /api/v1/admin/rollouts", h.rollout)
	mux.HandleFunc("GET /api/v1/admin/workers", h.workers)
	mux.HandleFunc("POST /api/v1/admin/workers/{worker_id}/{action}", h.workerAction)
	mux.HandleFunc("GET /api/v1/admin/requests", h.requests)
	mux.HandleFunc("DELETE /api/v1/admin/requests/{request_id}", h.cancelRequest)
}

func (h *AdminHandler) dashboard(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, adminDashboardHTML)
}

//go:embed dashboard.html
var adminDashboardHTML string

func expectedRevision(w http.ResponseWriter, r *http.Request) (uint64, bool) {
	raw := strings.Trim(r.Header.Get("If-Match"), "\"")
	if raw == "" {
		writeAPIError(w, http.StatusPreconditionRequired, "if_match_required", "if_match_required")

		return 0, false
	}

	revision, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_if_match", "invalid_if_match")

		return 0, false
	}

	return revision, true
}

func writeMutation(w http.ResponseWriter, record ConfigRecord, err error) {
	if errors.Is(err, ErrConfigConflict) {
		writeAPIError(w, http.StatusConflict, "revision_conflict", "revision_conflict")

		return
	}

	if errors.Is(err, config.ErrInvalidSnapshot) {
		writeAPIError(w, http.StatusUnprocessableEntity, "invalid_snapshot", err.Error())

		return
	}

	if err != nil {
		writeAPIError(w, http.StatusBadRequest, ErrorRegistry[InvalidRequest].Code, err.Error())

		return
	}

	w.Header().Set("ETag", fmt.Sprintf("\"%d\"", record.Revision))
	writeJSON(w, http.StatusOK, record)
}
