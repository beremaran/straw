package control

import (
	"context"
	"testing"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

func TestDeriveRuntimeState(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	timings := WorkerTimings{AvailabilityTimeout: 15 * time.Second, DeadTimeout: 30 * time.Second, DegradedTimeout: 10 * time.Second}

	ready := func(staleness time.Duration) runtimeStateFacts {
		return runtimeStateFacts{hasHeartbeat: true, health: strawpb.WorkerHealth_WORKER_HEALTH_READY, lastSeen: now.Add(-staleness)}
	}

	for _, test := range []struct {
		name    string
		timings WorkerTimings
		facts   runtimeStateFacts
		want    WorkerRuntimeState
	}{
		{name: "disabled beats ready", facts: func() runtimeStateFacts { f := ready(0); f.disabled = true; return f }(), want: RuntimeDisabled},
		{name: "dead past dead timeout", facts: ready(31 * time.Second), want: RuntimeDead},
		{name: "dead timeout boundary is unavailable", facts: ready(30 * time.Second), want: RuntimeUnavailable},
		{name: "unavailable past availability timeout", facts: ready(16 * time.Second), want: RuntimeUnavailable},
		{name: "draining from setting", facts: func() runtimeStateFacts { f := ready(0); f.draining = true; return f }(), want: RuntimeDraining},
		{name: "stale draining is unavailable", facts: func() runtimeStateFacts { f := ready(20 * time.Second); f.draining = true; return f }(), want: RuntimeUnavailable},
		{name: "no heartbeat is registered", facts: runtimeStateFacts{lastSeen: now}, want: RuntimeRegistered},
		{name: "draining setting beats no heartbeat", facts: runtimeStateFacts{draining: true, lastSeen: now}, want: RuntimeDraining},
		{name: "missed heartbeats past degraded timeout is degraded", facts: ready(11 * time.Second), want: RuntimeDegraded},
		{name: "degraded timeout boundary is ready", facts: ready(10 * time.Second), want: RuntimeReady},
		{name: "fresh ready heartbeat is ready", facts: ready(0), want: RuntimeReady},
		{name: "unspecified health is registered", facts: runtimeStateFacts{hasHeartbeat: true, health: strawpb.WorkerHealth_WORKER_HEALTH_UNSPECIFIED, lastSeen: now}, want: RuntimeRegistered},
		{name: "unknown health is registered", facts: runtimeStateFacts{hasHeartbeat: true, health: strawpb.WorkerHealth(99), lastSeen: now}, want: RuntimeRegistered},
		{name: "unspecified health past degraded timeout stays registered", facts: runtimeStateFacts{hasHeartbeat: true, health: strawpb.WorkerHealth_WORKER_HEALTH_UNSPECIFIED, lastSeen: now.Add(-11 * time.Second)}, want: RuntimeRegistered},
		{name: "cooling down ready is cooldown", facts: func() runtimeStateFacts { f := ready(0); f.coolingDown = true; return f }(), want: RuntimeCooldown},
		{name: "cooling down degraded is cooldown", facts: func() runtimeStateFacts { f := ready(11 * time.Second); f.coolingDown = true; return f }(), want: RuntimeCooldown},
		{name: "cooling down draining stays draining", facts: func() runtimeStateFacts { f := ready(0); f.draining = true; f.coolingDown = true; return f }(), want: RuntimeDraining},
		{name: "cooling down registered stays registered", facts: runtimeStateFacts{coolingDown: true, lastSeen: now}, want: RuntimeRegistered},
		{name: "zero degraded timeout never degrades", timings: WorkerTimings{AvailabilityTimeout: 15 * time.Second, DeadTimeout: 30 * time.Second}, facts: ready(11 * time.Second), want: RuntimeReady},
		{name: "degraded timeout at availability never degrades", timings: WorkerTimings{AvailabilityTimeout: 15 * time.Second, DeadTimeout: 30 * time.Second, DegradedTimeout: 15 * time.Second}, facts: ready(11 * time.Second), want: RuntimeReady},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			useTimings := test.timings
			if useTimings == (WorkerTimings{}) {
				useTimings = timings
			}
			if got := deriveRuntimeState(useTimings, test.facts, now); got != test.want {
				t.Fatalf("deriveRuntimeState() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDefaultWorkerTimingsDegradedWindow(t *testing.T) {
	t.Parallel()

	timings := DefaultWorkerTimings()
	if timings.DegradedTimeout <= 0 || timings.DegradedTimeout >= timings.AvailabilityTimeout || timings.AvailabilityTimeout >= timings.DeadTimeout {
		t.Fatalf("DefaultWorkerTimings() = %+v, want 0 < DegradedTimeout < AvailabilityTimeout < DeadTimeout", timings)
	}
}

func TestRegistryReportsDegradedAfterMissedHeartbeats(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), func() time.Time { return now })

	outcome, err := registry.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: localWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 2,
	})
	if err != nil || !outcome.OK {
		t.Fatalf("Register() = %+v, %v; want success", outcome, err)
	}

	_, err = registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
		WorkerId: localWorkerID, SessionId: outcome.SessionID, Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, AvailableCapacity: 1,
	})
	if err != nil {
		t.Fatalf("Heartbeat() = %v; want success", err)
	}

	now = now.Add(11 * time.Second)
	workers := registry.Workers()
	if len(workers) != 1 || workers[0].State != RuntimeDegraded {
		t.Fatalf("Workers() after missed heartbeats = %+v, want one degraded worker", workers)
	}

	candidates := registry.CandidatesForPool("default")
	if len(candidates) != 1 || !candidates[0].Degraded {
		t.Fatalf("CandidatesForPool() after missed heartbeats = %+v, want one degraded candidate", candidates)
	}

	now = now.Add(5 * time.Second)
	workers = registry.Workers()
	if len(workers) != 1 || workers[0].State != RuntimeUnavailable {
		t.Fatalf("Workers() past availability timeout = %+v, want one unavailable worker", workers)
	}

	now = now.Add(15 * time.Second)
	workers = registry.Workers()
	if len(workers) != 1 || workers[0].State != RuntimeDead {
		t.Fatalf("Workers() past dead timeout = %+v, want one dead worker", workers)
	}
}
