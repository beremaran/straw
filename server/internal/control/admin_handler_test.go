package control

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminHandlerRequiresDedicatedBearerAndIfMatch(t *testing.T) {
	t.Parallel()
	admin := newTestAdmin(t).admin
	auth, err := NewAdminAuthenticator("admin-secret")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewAdminHandler(admin, auth).Register(mux)

	unauthorized := httptest.NewRecorder()
	mux.ServeHTTP(unauthorized, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/admin/config", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized code = %d", unauthorized.Code)
	}
	var unauthorizedError ErrorResponse
	err = json.Unmarshal(unauthorized.Body.Bytes(), &unauthorizedError)
	if err != nil {
		t.Fatalf("decode unauthorized error: %v", err)
	}
	if unauthorizedError.Category != errorCategoryControl || unauthorizedError.Code != "admin_auth_required" || unauthorizedError.Message != "admin_auth_required" || unauthorizedError.RequestID == "" {
		t.Fatalf("unauthorized error = %+v", unauthorizedError)
	}

	current, _ := admin.store.Current()
	raw, err := json.Marshal(current.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	missingPrecondition := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/api/v1/admin/config", bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer admin-secret")
	mux.ServeHTTP(missingPrecondition, req)
	if missingPrecondition.Code != http.StatusPreconditionRequired {
		t.Fatalf("missing If-Match code = %d", missingPrecondition.Code)
	}
	var preconditionError ErrorResponse
	err = json.Unmarshal(missingPrecondition.Body.Bytes(), &preconditionError)
	if err != nil {
		t.Fatalf("decode precondition error: %v", err)
	}
	if preconditionError.Code != "if_match_required" || preconditionError.RequestID == "" {
		t.Fatalf("precondition error = %+v", preconditionError)
	}
}

func TestAdminHandlerRejectsTrailingJSONWithCommonErrorEnvelope(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	auth, err := NewAdminAuthenticator("admin-secret")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewAdminHandler(fixture.admin, auth).Register(mux)
	current, err := fixture.admin.store.Current()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(current.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	body := append([]byte(nil), raw...)
	body = append(body, []byte(` {}`)...)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/api/v1/admin/config", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer admin-secret")
	req.Header.Set("If-Match", `"1"`)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT code = %d, body = %s; want 400", rec.Code, rec.Body.String())
	}
	var response ErrorResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if response.Code != ErrorRegistry[InvalidRequest].Code || response.RequestID == "" {
		t.Fatalf("PUT error = %+v", response)
	}
}

func TestDashboardContainsAllAdministrativeActions(t *testing.T) {
	t.Parallel()
	admin := newTestAdmin(t).admin
	auth, err := NewAdminAuthenticator("secret")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewAdminHandler(admin, auth).Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/", nil))
	for _, action := range []string{"saveConfig", "drain", "undrain", "disable", "enable", "rollback", "cancelReq"} {
		if !bytes.Contains(rec.Body.Bytes(), []byte(action)) {
			t.Fatalf("dashboard missing action %q", action)
		}
	}
}

func TestAdminPutInvalidSnapshotReturns422AndDoesNotActivate(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	auth, err := NewAdminAuthenticator("admin-secret")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewAdminHandler(fixture.admin, auth).Register(mux)
	current, _ := fixture.admin.store.Current()
	invalid := current.Snapshot.Clone()
	invalid.RoutingRules[0].AllowStickyFallback = true
	raw, err := json.Marshal(invalid)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/api/v1/admin/config", bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer admin-secret")
	req.Header.Set("If-Match", "1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PUT code = %d, body = %s; want 422", rec.Code, rec.Body.String())
	}
	got, _ := fixture.admin.store.Current()
	if got.Revision != current.Revision || fixture.admin.cache.Snapshot().ConfigVersion != current.Snapshot.ConfigVersion {
		t.Fatal("invalid PUT changed durable or active configuration")
	}
}
