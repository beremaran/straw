package control

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProxyHandlerDispatchesAbsoluteFormHTTP(t *testing.T) {
	t.Parallel()

	dispatcher := &proxyDispatcherStub{}
	handler := testProxyHandler(t, 1024, mustDeploymentAuthenticator(t, "secret"), dispatcher, dispatcher)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "http://example.com/path?q=1", bytes.NewBufferString("payload"))
	req.Header.Set("Proxy-Authorization", "Bearer secret")
	req.Header.Set("Authorization", "Bearer destination-token")
	req.Header.Set("X-Straw-Route-Tags", "datacenter, edge")
	req.Header.Set("X-Straw-Route-Country", "au")
	req.Header.Set("X-Straw-Route-Region", "ap-southeast-2")
	req.Header.Set("X-Straw-Route-IP-Type", routingIPType)
	req.Header.Set("X-Straw-Route-Sticky-Session", testStickySessionID)
	req.Header.Set("X-Straw-Future-Control", "must-not-forward")
	req.Header.Set(headerCanonicalConnection, "x-HoP, "+testProxyOtherHopHeaderName)
	req.Header.Set(testProxyHopHeaderName, "remove-me")
	req.Header.Set(testProxyOtherHopHeaderName, "remove-me-too")
	req.Header.Add("X-Keep", "one")
	req.Header.Add("X-Keep", "two")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated || rec.Body.String() != "proxied" {
		t.Fatalf("response = %d %q, want 201 proxied", rec.Code, rec.Body.String())
	}
	if dispatcher.raw.Request.IngressType != IngressTypeHTTPProxy || dispatcher.raw.Request.URL.String() != "http://example.com/path?q=1" {
		t.Fatalf("dispatch request = %#v", dispatcher.raw.Request)
	}
	if got := dispatcher.raw.Request.Routing; got.Country != "AU" || got.Region != "ap-southeast-2" || got.IPType != routingIPType || got.StickySessionID != testStickySessionID || len(got.Tags) != 2 || got.Tags[1] != "edge" {
		t.Fatalf("routing hints = %+v", got)
	}
	if string(dispatcher.raw.Request.BodyData) != "payload" {
		t.Fatalf("request body = %q, want payload", dispatcher.raw.Request.BodyData)
	}
	if got := decodedHeaderValues(dispatcher.raw.Request.Headers, "Authorization"); len(got) != 1 || got[0] != "Bearer destination-token" {
		t.Fatalf("destination Authorization = %v", got)
	}
	if got := decodedHeaderValues(dispatcher.raw.Request.Headers, "X-Keep"); len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("X-Keep = %v", got)
	}
	for _, name := range []string{"Proxy-Authorization", headerCanonicalConnection, testProxyHopHeaderName, testProxyOtherHopHeaderName, headerCanonicalContentLength, "X-Straw-Route-Tags", "X-Straw-Route-Country", "X-Straw-Route-Region", "X-Straw-Route-IP-Type", "X-Straw-Route-Sticky-Session", "X-Straw-Future-Control"} {
		if got := decodedHeaderValues(dispatcher.raw.Request.Headers, name); len(got) != 0 {
			t.Fatalf("stripped header %s = %v", name, got)
		}
	}
}
