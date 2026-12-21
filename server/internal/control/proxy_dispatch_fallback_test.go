package control

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestDispatchAssignmentFallbackReturnsBufferedResponse(t *testing.T) {
	conn, dispatcher, attempts := newProxyDispatchE2E(t, false, IngressTypeHTTPProxy)
	defer conn.Close()

	request := &ValidatedRequest{
		Method:      http.MethodGet,
		URL:         &url.URL{Scheme: "http", Host: "buffered.test", Path: "/"},
		Routing:     RoutingHints{Country: "AU"},
		IngressType: IngressTypeHTTPProxy,
	}
	response, perr := dispatcher.Dispatch(context.Background(), DispatchInput{
		RequestID: "buffered-fallback",
		Identity:  Identity{APIKeyID: deploymentIdentityID, ScopeType: ScopeDeployment},
		Request:   request,
	})
	if perr != nil || response.Status != http.StatusOK || response.Body.DataBase64 != base64.StdEncoding.EncodeToString([]byte("ok")) {
		t.Fatalf("buffered response=%+v err=%v", response, perr)
	}
	if got := []string{<-attempts, <-attempts}; got[0] != proxyTestWorkerA || got[1] != proxyTestWorkerB {
		t.Fatalf("assignment attempts = %v, want [%s %s]", got, proxyTestWorkerA, proxyTestWorkerB)
	}
}

func TestProxyHTTPAssignmentFallbackPreservesHintsAndStickySelection(t *testing.T) {
	conn, dispatcher, attempts := newProxyDispatchE2E(t, false, IngressTypeHTTPProxy)
	defer conn.Close()

	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	request := func() *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil)
		req.Header.Set("Proxy-Authorization", "Bearer secret")
		req.Header.Set("X-Straw-Route-Tags", routingIPType)
		req.Header.Set("X-Straw-Route-Country", "au")
		req.Header.Set("X-Straw-Route-Sticky-Session", "checkout-42")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		return rec
	}

	if rec := request(); rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("first proxy response = %d %q, want 200 ok", rec.Code, rec.Body.String())
	}
	if rec := request(); rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("sticky proxy response = %d %q, want 200 ok", rec.Code, rec.Body.String())
	}

	got := []string{<-attempts, <-attempts, <-attempts}
	want := []string{proxyTestWorkerA, proxyTestWorkerB, proxyTestWorkerB}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("assignment attempts = %v, want %v", got, want)
		}
	}
}

func TestProxyHTTPNeverFallsBackAfterResponseBytes(t *testing.T) {
	conn, dispatcher, attempts := newProxyDispatchE2E(t, true, IngressTypeHTTPProxy)
	defer conn.Close()

	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil)
	req.Header.Set("Proxy-Authorization", "Bearer secret")
	req.Header.Set("X-Straw-Route-Country", "AU")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("response = %d, want committed upstream status 502", rec.Code)
	}
	select {
	case got := <-attempts:
		if got != proxyTestWorkerA {
			t.Fatalf("attempt worker = %q, want %s", got, proxyTestWorkerA)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for assignment")
	}
	select {
	case got := <-attempts:
		t.Fatalf("post-response fallback assignment = %q, want none", got)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestProxyConnectAssignmentFallbackAndOpaqueCommitBoundary(t *testing.T) {
	t.Run("assignment fallback", func(t *testing.T) {
		conn, dispatcher, attempts := newProxyDispatchE2E(t, false, IngressTypeConnect)
		defer conn.Close()

		request := &ValidatedRequest{Method: http.MethodConnect, URL: &url.URL{Scheme: IngressTypeConnect, Host: proxyTestAuthority}, Routing: RoutingHints{Country: "AU"}, IngressType: IngressTypeConnect}
		var tunnel bytes.Buffer
		response, perr := dispatcher.DispatchTunnel(context.Background(), DispatchInput{RequestID: "connect-fallback", Identity: Identity{}, Request: request}, &tunnel)
		if perr != nil || response.Status != http.StatusOK || tunnel.String() != "HTTP/1.1 200 Connection Established\r\n\r\nok" {
			t.Fatalf("connect fallback response=%+v err=%v bytes=%q", response, perr, tunnel.String())
		}
		if got := []string{<-attempts, <-attempts}; got[0] != proxyTestWorkerA || got[1] != proxyTestWorkerB {
			t.Fatalf("connect assignment attempts = %v, want [%s %s]", got, proxyTestWorkerA, proxyTestWorkerB)
		}
	})

	t.Run("no replay after established", func(t *testing.T) {
		conn, dispatcher, attempts := newProxyDispatchE2E(t, true, IngressTypeConnect)
		defer conn.Close()

		request := &ValidatedRequest{Method: http.MethodConnect, URL: &url.URL{Scheme: IngressTypeConnect, Host: proxyTestAuthority}, Routing: RoutingHints{Country: "AU"}, IngressType: IngressTypeConnect}
		var tunnel bytes.Buffer
		response, perr := dispatcher.DispatchTunnel(context.Background(), DispatchInput{RequestID: "connect-committed", Identity: Identity{}, Request: request}, io.ReadWriter(&tunnel))
		if perr == nil || response.Status != http.StatusOK || !bytes.HasPrefix(tunnel.Bytes(), []byte("HTTP/1.1 200 Connection Established\r\n\r\n")) {
			t.Fatalf("connect committed response=%+v err=%v bytes=%q", response, perr, tunnel.String())
		}
		select {
		case got := <-attempts:
			if got != proxyTestWorkerA {
				t.Fatalf("committed connect worker = %q, want %s", got, proxyTestWorkerA)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for committed connect assignment")
		}
		select {
		case got := <-attempts:
			t.Fatalf("post-establishment fallback assignment = %q, want none", got)
		case <-time.After(100 * time.Millisecond):
		}
	})
}
