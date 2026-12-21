package control

import (
	_ "embed"
	"fmt"
	"net/http"

	"github.com/beremaran/straw/server/internal/config"
)

func (h *AdminHandler) authorized(w http.ResponseWriter, r *http.Request) (Identity, bool) {
	if h.auth == nil {
		writeAPIError(w, http.StatusUnauthorized, "admin_auth_required", "admin_auth_required")

		return Identity{}, false
	}

	identity, err := h.auth.AuthenticateScoped(r.Header.Get("Authorization"), ScopeAdmin)
	if err != nil {
		writeAPIError(w, http.StatusUnauthorized, "admin_auth_required", "admin_auth_required")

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
		writeAPIError(w, http.StatusInternalServerError, "admin_internal_error", fmt.Errorf("read current runtime configuration: %w", err).Error())

		return
	}

	w.Header().Set("ETag", fmt.Sprintf("\"%d\"", record.Revision))
	writeJSON(w, http.StatusOK, record)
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

	err := decodeStrict(http.MaxBytesReader(w, r.Body, maxHandlerBodyBytes), &snapshot)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, ErrorRegistry[InvalidRequest].Code, err.Error())

		return
	}

	record, err := h.service.Update(revision, snapshot, identity.APIKeyID, ConfigAction{Kind: ConfigActionUpdate})
	writeMutation(w, record, err)
}

func (h *AdminHandler) history(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}

	records, err := h.service.store.History()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "admin_internal_error", fmt.Errorf("read runtime configuration history: %w", err).Error())

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{adminItemsKey: records})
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

	err := decodeStrict(http.MaxBytesReader(w, r.Body, maxHandlerBodyBytes), &body)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, ErrorRegistry[InvalidRequest].Code, err.Error())

		return
	}

	record, err := h.service.Rollback(revision, body.ConfigVersion, identity.APIKeyID)
	writeMutation(w, record, err)
}
