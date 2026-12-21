package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/beremaran/straw/server/internal/cmdshared"
	"github.com/beremaran/straw/server/internal/control"
)

func TestHealthzAlwaysOK(t *testing.T) {
	t.Parallel()

	ready := &atomic.Bool{}
	mux := cmdshared.HealthMux(ready, prometheus.NewRegistry(), nil)

	for _, r := range []bool{true, false} {
		ready.Store(r)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("/healthz with ready=%v code = %d, want 200", r, rec.Code)
		}
	}
}

func TestReadyzReflectsReadiness(t *testing.T) {
	t.Parallel()

	ready := &atomic.Bool{}
	mux := cmdshared.HealthMux(ready, prometheus.NewRegistry(), nil)

	ready.Store(true)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/readyz ready code = %d, want 200", rec.Code)
	}

	ready.Store(false)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("/readyz draining code = %d, want 503", rec.Code)
	}
}

func TestReadyzReflectsSharedState(t *testing.T) {
	t.Parallel()
	ready := &atomic.Bool{}
	ready.Store(true)
	sharedReady := &atomic.Bool{}
	sharedReady.Store(false)
	mux := cmdshared.HealthMux(ready, prometheus.NewRegistry(), func(context.Context) bool { return sharedReady.Load() })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("/readyz during shared-state outage = %d", rec.Code)
	}
	sharedReady.Store(true)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/readyz after shared-state recovery = %d", rec.Code)
	}
}

func TestMetricsServesRegisteredSeries(t *testing.T) {
	t.Parallel()

	reg := prometheus.NewRegistry()
	metrics := control.NewMetrics(reg)

	metrics.IncActiveRequests()

	mux := cmdshared.HealthMux(&atomic.Bool{}, reg, nil)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("/metrics code = %d, want 200", rec.Code)
	}

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("read /metrics body: %v", err)
	}

	if !strings.Contains(string(body), "straw_active_requests 1") {
		t.Fatalf("/metrics body missing straw_active_requests 1:\n%s", body)
	}
}
