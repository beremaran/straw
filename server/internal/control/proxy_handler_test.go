package control

import (
	"bufio"
	"context"
	"encoding/base64"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	headerCanonicalConnection   = "Connection"
	testProxyKeepHeaderName     = "X-Keep"
	testProxyHopHeaderName      = "X-Hop"
	testProxyOtherHopHeaderName = "X-Also"
	testStrawInternalHeaderName = "X-Straw-Internal"
)

func TestReadBoundedProxyBodyHandlesMaximumLimit(t *testing.T) {
	t.Parallel()

	body, validationError := readBoundedProxyBody(io.NopCloser(strings.NewReader("payload")), math.MaxUint64)
	if validationError != nil || string(body) != "payload" {
		t.Fatalf("readBoundedProxyBody() = (%q, %+v), want payload without an error", body, validationError)
	}
}

func TestProxyRequestHeaderPolicy(t *testing.T) {
	t.Parallel()

	headers, err := proxyRequestHeaders(http.Header{
		"cOnNeCtIoN":            {"x-HoP"},
		testProxyHopHeaderName:  {"remove-me"},
		"uPgRaDe":               {"websocket"},
		testProxyKeepHeaderName: {"ok"},
	})
	if err != nil {
		t.Fatalf("proxyRequestHeaders() error = %v", err)
	}

	if got := decodedHeaderValues(headers, testProxyKeepHeaderName); len(got) != 1 || got[0] != "ok" {
		t.Fatalf("X-Keep = %v, want ok", got)
	}
	for _, name := range []string{headerCanonicalConnection, testProxyHopHeaderName, "Upgrade"} {
		if got := decodedHeaderValues(headers, name); len(got) != 0 {
			t.Errorf("%s = %v, want it stripped", name, got)
		}
	}
	_, hostErr := proxyRequestHeaders(http.Header{"hOsT": {"destination.example"}})
	if hostErr == nil {
		t.Fatal("proxyRequestHeaders() accepted a client-supplied Host header")
	}
}

func TestRawProxyResponseStripsHopByHopHeaders(t *testing.T) {
	t.Parallel()

	headers := []*strawpb.Header{
		{Name: "cOnNeCtIoN", Value: []byte("x-HoP, " + testProxyOtherHopHeaderName)},
		{Name: testProxyHopHeaderName, Value: []byte("remove-me")},
		{Name: testProxyOtherHopHeaderName, Value: []byte("remove-me-too")},
		{Name: "Proxy-Authenticate", Value: []byte("Basic")},
		{Name: testStrawInternalHeaderName, Value: []byte("hidden")},
		{Name: "Host", Value: []byte("response.example")},
		{Name: "X-Keep", Value: []byte("ok")},
	}
	rec := httptest.NewRecorder()
	writeRawResponseStart(rec, http.StatusOK, headers)

	for _, name := range []string{headerCanonicalConnection, testProxyHopHeaderName, testProxyOtherHopHeaderName, "Proxy-Authenticate", testStrawInternalHeaderName} {
		if got := rec.Header().Values(name); len(got) != 0 {
			t.Errorf("response header %s = %v, want it stripped", name, got)
		}
	}
	for name, want := range map[string]string{"Host": "response.example", "X-Keep": "ok"} {
		if got := rec.Header().Get(name); got != want {
			t.Errorf("response header %s = %q, want %q", name, got, want)
		}
	}
}

type proxyDispatcherStub struct {
	raw      DispatchInput
	tunnel   DispatchInput
	tunnelFn func(context.Context, DispatchInput, io.ReadWriter) (SuccessResponse, *PipelineError)
}

func (s *proxyDispatcherStub) DispatchRaw(_ context.Context, in DispatchInput, w http.ResponseWriter) (SuccessResponse, *PipelineError, bool) {
	s.raw = in
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte("proxied"))

	return SuccessResponse{Status: http.StatusCreated}, nil, true
}

func (s *proxyDispatcherStub) DispatchTunnel(ctx context.Context, in DispatchInput, rw io.ReadWriter) (SuccessResponse, *PipelineError) {
	s.tunnel = in
	if s.tunnelFn != nil {
		return s.tunnelFn(ctx, in, rw)
	}

	return SuccessResponse{Status: http.StatusOK}, nil
}

type hijackResponseWriter struct {
	conn   net.Conn
	header http.Header
}

func (w *hijackResponseWriter) Header() http.Header         { return w.header }
func (w *hijackResponseWriter) WriteHeader(_ int)           {}
func (w *hijackResponseWriter) Write(p []byte) (int, error) { return w.conn.Write(p) }
func (w *hijackResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return w.conn, bufio.NewReadWriter(bufio.NewReader(w.conn), bufio.NewWriter(w.conn)), nil
}

func decodedHeaderValues(headers []HeaderPair, name string) []string {
	var values []string
	for _, header := range headers {
		if !strings.EqualFold(header.Name, name) {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(header.Value)
		if err == nil {
			values = append(values, string(decoded))
		}
	}

	return values
}
