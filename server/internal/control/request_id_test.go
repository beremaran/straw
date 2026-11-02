package control

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestRequestIDsAreUnique128BitHexValuesAcrossHandlers(t *testing.T) {
	t.Parallel()

	pattern := regexp.MustCompile(`^req_[0-9a-f]{32}$`)
	seen := make(map[string]struct{}, 128)
	requestHandler := testRequestHandler(t, 1024, 1000, NewDeploymentAuthenticator("secret"), &receiptDispatcherStub{}, NewConfigCache(config.NewSnapshot(1)), nil)
	proxyDispatcher := &proxyDispatcherStub{}
	proxyHandler := testProxyHandler(t, 1024, NewDeploymentAuthenticator("secret"), proxyDispatcher, proxyDispatcher)

	for range 64 {
		apiRecorder := httptest.NewRecorder()
		apiRequest := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/requests", nil)
		requestHandler.ServeHTTP(apiRecorder, apiRequest)

		proxyRecorder := httptest.NewRecorder()
		proxyRequest := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://destination.test/", nil)
		proxyHandler.ServeHTTP(proxyRecorder, proxyRequest)

		for _, response := range []struct {
			status int
			rec    *httptest.ResponseRecorder
		}{
			{http.StatusUnauthorized, apiRecorder},
			{http.StatusProxyAuthRequired, proxyRecorder},
		} {
			if response.rec.Code != response.status {
				t.Fatalf("status = %d, want %d", response.rec.Code, response.status)
			}

			var body ErrorResponse
			err := json.Unmarshal(response.rec.Body.Bytes(), &body)
			if err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if !pattern.MatchString(body.RequestID) {
				t.Fatalf("request_id = %q, want req_ followed by 32 lowercase hexadecimal digits", body.RequestID)
			}
			if _, exists := seen[body.RequestID]; exists {
				t.Fatalf("duplicate request_id %q", body.RequestID)
			}
			seen[body.RequestID] = struct{}{}
		}
	}
}
