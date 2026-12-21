package control

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminHTTPConfigActivationAndRollback(t *testing.T) {
	t.Parallel()

	fixture := newTestAdmin(t)
	auth, err := NewDeploymentAndAdminAuthenticator("deployment-secret", "admin-secret")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewAdminHandler(fixture.admin, auth).Register(mux)

	current, err := fixture.store.Current()
	if err != nil {
		t.Fatal(err)
	}
	updatedSnapshot := current.Snapshot.Clone()
	updatedSnapshot.MaxTimeoutMs = 120_000
	raw, err := json.Marshal(updatedSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	put := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/api/v1/admin/config", bytes.NewReader(raw))
	put.Header.Set("Authorization", "Bearer admin-secret")
	put.Header.Set("If-Match", `"1"`)
	putRec := httptest.NewRecorder()
	mux.ServeHTTP(putRec, put)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200 (body %s)", putRec.Code, putRec.Body.String())
	}
	var activated ConfigRecord
	if err := json.Unmarshal(putRec.Body.Bytes(), &activated); err != nil {
		t.Fatal(err)
	}
	if activated.Snapshot.ConfigVersion != 2 || activated.Snapshot.MaxTimeoutMs != 120_000 {
		t.Fatalf("activated record = %+v, want version 2 with MaxTimeoutMs 120000", activated)
	}
	if got := fixture.admin.cache.Snapshot().MaxTimeoutMs; got != 120_000 {
		t.Fatalf("cache MaxTimeoutMs = %d, want 120000 after activation", got)
	}

	rollbackBody := json.RawMessage(`{"config_version":1}`)
	rollback := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/admin/config/rollback", bytes.NewReader(rollbackBody))
	rollback.Header.Set("Authorization", "Bearer admin-secret")
	rollback.Header.Set("If-Match", `"2"`)
	rollbackRec := httptest.NewRecorder()
	mux.ServeHTTP(rollbackRec, rollback)
	if rollbackRec.Code != http.StatusOK {
		t.Fatalf("rollback status = %d, want 200 (body %s)", rollbackRec.Code, rollbackRec.Body.String())
	}
	var rolled ConfigRecord
	if err := json.Unmarshal(rollbackRec.Body.Bytes(), &rolled); err != nil {
		t.Fatal(err)
	}
	if rolled.Snapshot.ConfigVersion != 3 || rolled.Snapshot.MaxTimeoutMs != current.Snapshot.MaxTimeoutMs {
		t.Fatalf("rolled record = %+v, want version 3 restoring MaxTimeoutMs %d", rolled, current.Snapshot.MaxTimeoutMs)
	}
	if rolled.Action != (ConfigAction{Kind: ConfigActionRollback, ConfigVersion: 1}) {
		t.Fatalf("rolled action = %+v, want rollback_from_1", rolled.Action)
	}
	if got := fixture.admin.cache.Snapshot().MaxTimeoutMs; got != current.Snapshot.MaxTimeoutMs {
		t.Fatalf("cache MaxTimeoutMs = %d, want %d after rollback", got, current.Snapshot.MaxTimeoutMs)
	}
}
