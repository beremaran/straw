package control

import (
	"context"
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
	"github.com/beremaran/straw/server/internal/fingerprint"
)

const localWorkerID = "local-worker"

func TestNormalizedRegistrationCountries(t *testing.T) {
	t.Parallel()

	got, ok := normalizedRegistrationCountries([]string{"au", "US"})
	if !ok || len(got) != 2 || got[0] != "AU" || got[1] != "US" {
		t.Fatalf("normalizedRegistrationCountries() = %v, %v; want [AU US], true", got, ok)
	}

	if _, ok := normalizedRegistrationCountries([]string{"AUS"}); ok {
		t.Fatal("normalizedRegistrationCountries() ok = true, want false for three-letter code")
	}
}

func TestDeploymentWorkerRegistryRoutesUnprovisionedWorker(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	outcome, err := registry.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: localWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 4,
	})
	if err != nil || !outcome.OK {
		t.Fatalf("Register() = %+v, %v; want success", outcome, err)
	}

	ok, err := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
		WorkerId: localWorkerID, SessionId: outcome.SessionID,
		Health: strawpb.WorkerHealth_WORKER_HEALTH_READY,
	})
	if err != nil || !ok {
		t.Fatalf("Heartbeat() = %v, %v; want success", ok, err)
	}

	candidates := registry.CandidatesForPool("default")
	if len(candidates) != 1 || candidates[0].WorkerID != localWorkerID {
		t.Fatalf("CandidatesForPool() = %+v, want local-worker", candidates)
	}
}

func TestWorkerRegistrationRejectsUnknownTypedCapabilities(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	requests := []*strawpb.RegisterRequest{
		{WorkerId: "unknown-executor", ExecutorType: strawpb.ExecutorType(99)},
		{WorkerId: "unknown-ingress", ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, SupportedIngressModes: []strawpb.IngressMode{strawpb.IngressMode(99)}},
	}
	for _, request := range requests {
		outcome, err := registerWithProtocol(context.Background(), registry, request, egressproto.ProtocolMajor, egressproto.ProtocolMinor)
		if err != nil || outcome.OK || outcome.Reason != rejectCapabilityScope {
			t.Errorf("Register(%s) = %+v, %v; want capability rejection", request.GetWorkerId(), outcome, err)
		}
	}
}

func TestWorkerHeartbeatIgnoresUnknownHealthValue(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	request := &strawpb.RegisterRequest{
		WorkerId: localWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 4,
	}
	outcome, err := registry.Register(context.Background(), request)
	if err != nil || !outcome.OK {
		t.Fatalf("Register() = %+v, %v; want success", outcome, err)
	}

	for _, health := range []strawpb.WorkerHealth{
		strawpb.WorkerHealth_WORKER_HEALTH_READY,
		strawpb.WorkerHealth(99),
	} {
		ok, heartbeatErr := registry.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{
			WorkerId: localWorkerID, SessionId: outcome.SessionID, Health: health,
		})
		if heartbeatErr != nil || !ok {
			t.Fatalf("Heartbeat(%v) = %v, %v; want success", health, ok, heartbeatErr)
		}
	}

	workers := registry.Workers()
	if len(workers) != 1 || workers[0].State != RuntimeReady {
		t.Fatalf("worker state after unknown health heartbeat = %+v, want one ready worker", workers)
	}
}

func TestWorkerRegistrationAcceptsOnlyExactCatalogueCapabilities(t *testing.T) {
	t.Parallel()

	registry := NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil)
	request := func(id string, profiles []string) *strawpb.RegisterRequest {
		return &strawpb.RegisterRequest{
			WorkerId: id, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 4, SupportedFingerprintProfiles: profiles,
		}
	}

	outcome, err := registry.Register(context.Background(), request("complete-catalogue", fingerprint.Names()))
	if err != nil || !outcome.OK {
		t.Fatalf("complete catalogue registration = %+v, %v; want success", outcome, err)
	}

	for _, test := range []struct {
		name     string
		profiles []string
	}{
		{name: "unknown", profiles: []string{"firefox_999"}},
		{name: "duplicate", profiles: []string{fingerprintProfileChrome120, fingerprintProfileChrome120}},
	} {
		outcome, err = registry.Register(context.Background(), request(test.name, test.profiles))
		if err != nil || outcome.OK || outcome.Reason != rejectCapabilityScope {
			t.Errorf("%s registration = %+v, %v; want capability rejection", test.name, outcome, err)
		}
	}
}
