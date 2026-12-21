package control

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/beremaran/straw/sdks/go/egressproto"
	"github.com/beremaran/straw/server/internal/config"
	"github.com/beremaran/straw/server/internal/natsx"
)

func BenchmarkDispatchToAssignment(b *testing.B) {
	snapshot := config.NewSnapshot(1)
	snapshot.DefaultTimeoutMs = 2000
	snapshot.MaxTimeoutMs = 5000
	snapshot.ExecutorPools = []config.ExecutorPool{{ID: "bench-pool", ExecutorType: errorCategoryEgress, Enabled: true}}
	snapshot.RoutingRules = []config.RoutingRule{{ID: "bench-route", Enabled: true, TargetPoolID: "bench-pool"}}

	cache := NewConfigCache(snapshot)
	dispatcher, err := NewDefaultRequestDispatcher(RequestDispatcherOptions{
		ConfigCache: cache,
		Workers:     testRoutingCandidates{"bench-pool": {{WorkerID: "bench-worker", SessionID: "bench-session", AssignSubject: "assign.bench-worker", ExecutorType: errorCategoryEgress, IngressModes: []string{IngressTypeREST}, MaxConcurrency: 1, AvailableCap: 1}}},
		NATS:        &natsx.Connection{},
		InFlight:    NewInFlightRegistry(),
		Metrics:     NewMetrics(prometheus.NewRegistry()),
	})
	if err != nil {
		b.Fatalf("NewDefaultRequestDispatcher: %v", err)
	}

	target, err := url.Parse("https://example.com/bench")
	if err != nil {
		b.Fatal(err)
	}
	in := DispatchInput{
		RequestID: "bench-request",
		TraceID:   "bench-trace",
		Identity:  Identity{},
		Request:   &ValidatedRequest{Method: "GET", URL: target, IngressType: IngressTypeREST},
	}
	cached := cache.load()
	deadline := time.Now().Add(2 * time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		route := dispatcher.route(context.Background(), in, cached, dispatcher.opts.Workers)
		if !route.OK {
			b.Fatalf("route() = %+v, want OK", route)
		}
		if _, perr := dispatcher.resolveRouteExecution(in, cached, route, false); perr != nil {
			b.Fatalf("resolveRouteExecution: %+v", perr)
		}
		raw, err := egressproto.MarshalEnvelope(assignmentEnvelope(in, dispatcher.assignRequest(in), route.ProtocolMinor, deadline))
		if err != nil {
			b.Fatalf("MarshalEnvelope: %v", err)
		}
		if len(raw) == 0 {
			b.Fatal("assignment envelope marshaled to empty bytes")
		}
	}
}
