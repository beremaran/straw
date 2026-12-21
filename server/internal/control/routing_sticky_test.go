package control

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/beremaran/straw/server/internal/config"
)

func TestRouterStickySelection(t *testing.T) {
	sticky := NewStickyStore(nil)
	err := sticky.Set(context.Background(), routingSessionID, routingWorkerB, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rule := config.RoutingRule{ID: "sticky", Priority: 1, Enabled: true, TargetPoolID: routingPoolID, StickySessionTTLSeconds: 60}
	router := NewRouter(
		[]config.RoutingRule{rule},
		poolPolicyMap([]config.ExecutorPool{{ID: routingPoolID, Enabled: true}}),
		testRoutingCandidates{routingPoolID: {routingCandidate("worker-a"), routingCandidate(routingWorkerB)}},
		sticky,
		nil,
		nil,
	)

	outcome := router.Evaluate(context.Background(), RouteRequest{StickySessionID: routingSessionID, IngressType: IngressTypeREST})
	if !outcome.OK || !outcome.Sticky || outcome.WorkerID != routingWorkerB {
		t.Fatalf("sticky outcome = %+v, want %s sticky selection", outcome, routingWorkerB)
	}
}

func TestRouterStickyFallback(t *testing.T) {
	sticky := NewStickyStore(nil)
	err := sticky.Set(context.Background(), routingSessionID, "gone", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rule := config.RoutingRule{ID: "fallback", Priority: 1, Enabled: true, TargetPoolID: routingPoolID, StickySessionTTLSeconds: 60, AllowStickyFallback: true}
	router := NewRouter(
		[]config.RoutingRule{rule},
		poolPolicyMap([]config.ExecutorPool{{ID: routingPoolID, Enabled: true}}),
		testRoutingCandidates{routingPoolID: {routingCandidate("available")}},
		sticky,
		nil,
		nil,
	)

	outcome := router.Evaluate(context.Background(), RouteRequest{StickySessionID: routingSessionID, IngressType: IngressTypeREST})
	if !outcome.OK || outcome.WorkerID != "available" || !outcome.Sticky {
		t.Fatalf("sticky fallback outcome = %+v", outcome)
	}
	worker, ok, err := sticky.Get(context.Background(), routingSessionID)
	if err != nil || !ok || worker != "available" {
		t.Fatalf("sticky pin = %q, %v, %v; want available", worker, ok, err)
	}
}

func TestStickyStoreDeletesExpiredEntryOnGet(t *testing.T) {
	now := time.Unix(0, 0)
	store := NewStickyStore(func() time.Time { return now })
	err := store.Set(context.Background(), routingSessionID, routingWorkerB, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(time.Minute + time.Nanosecond)
	worker, ok, err := store.Get(context.Background(), routingSessionID)
	if err != nil || ok {
		t.Fatalf("expired sticky worker = %q, %v, %v; want a miss", worker, ok, err)
	}
	if got := len(store.entries); got != 0 {
		t.Fatalf("retained expired entries = %d, want 0", got)
	}
}

func TestStickyStoreSweepsExpiredEntries(t *testing.T) {
	now := time.Unix(0, 0)
	store := NewStickyStore(func() time.Time { return now })
	for i := range 10_000 {
		err := store.Set(context.Background(), "session-"+strconv.Itoa(i), routingWorkerB, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
	}

	now = now.Add(2 * time.Minute)
	err := store.Set(context.Background(), "active-session", routingWorkerB, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	if got := len(store.entries); got != 1 {
		t.Fatalf("retained sticky entries = %d, want only the active session", got)
	}
	worker, ok, err := store.Get(context.Background(), "active-session")
	if err != nil || !ok || worker != routingWorkerB {
		t.Fatalf("active sticky worker = %q, %v, %v; want %q, true", worker, ok, err, routingWorkerB)
	}
}

func TestRouterOmittedHintsUseUnconstrainedRule(t *testing.T) {
	rules := []config.RoutingRule{
		{ID: "country-only", Priority: 1, Enabled: true, TargetPoolID: "country", Match: config.MatchConditions{Country: "AU"}},
		{ID: routingDeploymentID, Priority: 10, Enabled: true, TargetPoolID: routingDeploymentID},
	}
	router := testRouter(rules, testRoutingCandidates{
		"country":           {{WorkerID: "country-worker", ExecutorType: routingExecutorType, AvailableCap: 1, IngressModes: []string{IngressTypeREST}}},
		routingDeploymentID: {{WorkerID: "default-worker", ExecutorType: routingExecutorType, AvailableCap: 1, IngressModes: []string{IngressTypeREST}}},
	})

	outcome := router.Evaluate(context.Background(), RouteRequest{IngressType: IngressTypeREST})
	if !outcome.OK || outcome.RuleID != routingDeploymentID || outcome.WorkerID != "default-worker" {
		t.Fatalf("omitted hints outcome = %+v, want unconstrained default rule", outcome)
	}
}
