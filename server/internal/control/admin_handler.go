package control

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

const adminItemsKey = "items"

var errSingleJSONValue = errors.New("request must contain one JSON value")

// AdminHandler exposes the deployment-scoped runtime administration surface.
type AdminHandler struct {
	service *AdminService
	auth    *AdminAuthenticator
}

// NewAdminHandler binds a service to its dedicated authenticator.
func NewAdminHandler(service *AdminService, auth *AdminAuthenticator) *AdminHandler {
	return &AdminHandler{service: service, auth: auth}
}

// Register adds every documented Admin/Config API and dashboard route.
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

func (h *AdminHandler) authorized(w http.ResponseWriter, r *http.Request) (Identity, bool) {
	if h.auth == nil {
		writeAdminError(w, http.StatusUnauthorized, "admin_auth_required")

		return Identity{}, false
	}

	identity, err := h.auth.Authenticate(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeAdminError(w, http.StatusUnauthorized, "admin_auth_required")

		return Identity{}, false
	}

	return identity, true
}

func (h *AdminHandler) getConfig(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	record, err := h.service.store.Current()
	if err != nil {
		writeAdminError(w, http.StatusInternalServerError, fmt.Errorf("read current runtime configuration: %w", err).Error())

		return
	}

	w.Header().Set("ETag", fmt.Sprintf("\"%d\"", record.Revision))
	writeAdminJSON(w, http.StatusOK, record)
}

func (h *AdminHandler) putConfig(w http.ResponseWriter, r *http.Request) {
	identity, ok := h.authorized(w, r)
	if !ok {
		return
	}

	revision, ok := expectedRevision(w, r)
	if !ok {
		return
	}

	var snapshot config.Snapshot

	err := decodeAdminJSON(r, &snapshot)
	if err != nil {
		writeAdminError(w, http.StatusBadRequest, err.Error())

		return
	}

	record, err := h.service.Update(revision, snapshot, identity.APIKeyID, "update")
	writeMutation(w, record, err)
}

func (h *AdminHandler) history(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	records, err := h.service.store.History()
	if err != nil {
		writeAdminError(w, http.StatusInternalServerError, fmt.Errorf("read runtime configuration history: %w", err).Error())

		return
	}

	writeAdminJSON(w, http.StatusOK, map[string]any{adminItemsKey: records})
}

func (h *AdminHandler) rollback(w http.ResponseWriter, r *http.Request) {
	identity, ok := h.authorized(w, r)
	if !ok {
		return
	}

	revision, ok := expectedRevision(w, r)
	if !ok {
		return
	}

	var body struct {
		ConfigVersion uint64 `json:"config_version"`
	}

	err := decodeAdminJSON(r, &body)
	if err != nil {
		writeAdminError(w, http.StatusBadRequest, err.Error())

		return
	}

	record, err := h.service.Rollback(revision, body.ConfigVersion, identity.APIKeyID)
	writeMutation(w, record, err)
}

func (h *AdminHandler) rollout(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	writeAdminJSON(w, http.StatusOK, h.service.Rollout())
}

func (h *AdminHandler) workers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	writeAdminJSON(w, http.StatusOK, map[string]any{adminItemsKey: h.service.workers.Workers()})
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

	record, err := h.service.SetWorker(revision, r.PathValue("worker_id"), r.PathValue("action"), identity.APIKeyID)
	writeMutation(w, record, err)
}

func (h *AdminHandler) requests(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	writeAdminJSON(w, http.StatusOK, map[string]any{adminItemsKey: h.service.inflight.Requests(r.Context())})
}

func (h *AdminHandler) cancelRequest(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	if !h.service.inflight.Cancel(r.Context(), r.PathValue("request_id")) {
		writeAdminError(w, http.StatusNotFound, "request_not_found")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func expectedRevision(w http.ResponseWriter, r *http.Request) (uint64, bool) {
	raw := strings.Trim(r.Header.Get("If-Match"), "\"")
	if raw == "" {
		writeAdminError(w, http.StatusPreconditionRequired, "if_match_required")

		return 0, false
	}

	revision, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		writeAdminError(w, http.StatusBadRequest, "invalid_if_match")

		return 0, false
	}

	return revision, true
}

func decodeAdminJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, maxHandlerBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(dst)
	if err != nil {
		return fmt.Errorf("decode administrative request: %w", err)
	}

	err = decoder.Decode(&struct{}{})
	if !errors.Is(err, io.EOF) {
		return errSingleJSONValue
	}

	return nil
}

func writeMutation(w http.ResponseWriter, record ConfigRecord, err error) {
	if errors.Is(err, ErrConfigConflict) {
		writeAdminError(w, http.StatusConflict, "revision_conflict")

		return
	}

	if errors.Is(err, config.ErrInvalidSnapshot) {
		writeAdminError(w, http.StatusUnprocessableEntity, err.Error())

		return
	}

	if err != nil {
		writeAdminError(w, http.StatusBadRequest, err.Error())

		return
	}

	w.Header().Set("ETag", fmt.Sprintf("\"%d\"", record.Revision))
	writeAdminJSON(w, http.StatusOK, record)
}

func writeAdminJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	encodeErr := json.NewEncoder(w).Encode(value)
	if encodeErr != nil {
		slog.Debug("write admin response failed", "error", encodeErr)
	}
}

func writeAdminError(w http.ResponseWriter, status int, message string) {
	writeAdminJSON(w, status, map[string]string{"error": message})
}
