package control

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyHandlerRejectsMalformedAndOversizedRoutingHintsAfterAuthentication(t *testing.T) {
	t.Parallel()

	for name, value := range map[string]string{
		"too-many-tags":    strings.Repeat("tag,", maxRoutingTags),
		"too-long-region":  strings.Repeat("r", maxRoutingValueBytes+1),
		"bad-country":      "AUS",
		"duplicate-sticky": "first",
	} {
		t.Run(name, func(t *testing.T) {
			dispatcher := &proxyDispatcherStub{}
			handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil)
			req.Header.Set("Proxy-Authorization", "Bearer secret")
			switch name {
			case "too-many-tags":
				req.Header.Set("X-Straw-Route-Tags", value)
			case "duplicate-sticky":
				req.Header.Add("X-Straw-Route-Sticky-Session", value)
				req.Header.Add("X-Straw-Route-Sticky-Session", "second")
			default:
				req.Header.Set("X-Straw-Route-"+map[string]string{"too-long-region": "Region", "bad-country": "Country"}[name], value)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest || dispatcher.raw.Request != nil {
				t.Fatalf("response = %d, dispatched=%#v; want 400 without dispatch", rec.Code, dispatcher.raw.Request)
			}
		})
	}
}

func TestProxyHandlerRequiresProxyAuthorization(t *testing.T) {
	t.Parallel()

	dispatcher := &proxyDispatcherStub{}
	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil))

	if rec.Code != http.StatusProxyAuthRequired || rec.Header().Get("Proxy-Authenticate") == "" {
		t.Fatalf("response = %d headers=%v, want proxy auth challenge", rec.Code, rec.Header())
	}
	if dispatcher.raw.Request != nil {
		t.Fatal("unauthorized request was dispatched")
	}
}

func TestProxyHandlerAuthenticatesBeforeParsingRoutingHints(t *testing.T) {
	t.Parallel()

	dispatcher := &proxyDispatcherStub{}
	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil)
	req.Header.Set("X-Straw-Route-Country", "not-a-country")
	req.Header.Set("Proxy-Authorization", "Bearer wrong")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusProxyAuthRequired || dispatcher.raw.Request != nil {
		t.Fatalf("response = %d, dispatched=%#v; want auth failure before hint validation", rec.Code, dispatcher.raw.Request)
	}
}

func TestProxyHandlerWrapSelectsIngressBeforeAPIPathRouting(t *testing.T) {
	t.Parallel()

	dispatcher := &proxyDispatcherStub{}
	proxy := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	apiCalled := false
	wrapped := proxy.Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		apiCalled = true
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "http://destination.test/api/v1/requests", nil)
	req.Header.Set("Proxy-Authorization", "Bearer secret")

	wrapped.ServeHTTP(rec, req)

	if apiCalled || dispatcher.raw.Request == nil {
		t.Fatalf("api_called=%v proxy_request=%#v", apiCalled, dispatcher.raw.Request)
	}
}

func TestProxyHandlerDispatchesAbsoluteFormHTTPWithBasicAuth(t *testing.T) {
	t.Parallel()

	dispatcher := &proxyDispatcherStub{}
	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "http://example.com/path?q=1", bytes.NewBufferString("payload"))
	req.Header.Set("Proxy-Authorization", basicProxyHeader("anyuser", "secret"))
	req.Header.Set("Authorization", "Bearer destination-token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated || rec.Body.String() != "proxied" {
		t.Fatalf("response = %d %q, want 201 proxied", rec.Code, rec.Body.String())
	}
	if dispatcher.raw.Request.IngressType != IngressTypeHTTPProxy || dispatcher.raw.Request.URL.String() != "http://example.com/path?q=1" {
		t.Fatalf("dispatch request = %#v", dispatcher.raw.Request)
	}
	if got := decodedHeaderValues(dispatcher.raw.Request.Headers, "Authorization"); len(got) != 1 || got[0] != "Bearer destination-token" {
		t.Fatalf("destination Authorization = %v", got)
	}
	if got := decodedHeaderValues(dispatcher.raw.Request.Headers, "Proxy-Authorization"); len(got) != 0 {
		t.Fatalf("forwarded Proxy-Authorization = %v", got)
	}
}

func TestProxyHandlerRejectsBadBasicCredentialsWithBothSchemes(t *testing.T) {
	t.Parallel()

	dispatcher := &proxyDispatcherStub{}
	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil)
	req.Header.Set("Proxy-Authorization", basicProxyHeader("anyuser", "wrong"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusProxyAuthRequired || dispatcher.raw.Request != nil {
		t.Fatalf("response = %d, dispatched=%#v; want 407 without dispatch", rec.Code, dispatcher.raw.Request)
	}
	challenge := rec.Header().Get("Proxy-Authenticate")
	if !strings.Contains(challenge, "Bearer") || !strings.Contains(challenge, "Basic") {
		t.Fatalf("Proxy-Authenticate = %q, want both Bearer and Basic", challenge)
	}
}
