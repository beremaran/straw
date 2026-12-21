package control

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/beremaran/straw/sdks/go/egressproto"
	"github.com/beremaran/straw/server/internal/config"
	internalegress "github.com/beremaran/straw/server/internal/egress"
	"github.com/beremaran/straw/server/internal/natsx"
)

type loopbackResolver struct{}

func (loopbackResolver) LookupIPAddr(_ context.Context, _ string) ([]net.IPAddr, error) {
	return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
}

func (loopbackResolver) LookupCNAME(_ context.Context, _ string) ([]string, error) { return nil, nil }

func startE2EWorker(t *testing.T, conn *natsx.Connection, workerID string) {
	t.Helper()
	executor := internalegress.NewExecutor(internalegress.ExecutorOptions{Resolver: loopbackResolver{}})
	worker, err := internalegress.NewWorker(conn, internalegress.Identity{WorkerID: workerID}, executor, workerID+"-session", 1)
	if err != nil {
		t.Fatalf("new egress worker: %v", err)
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- worker.Serve(stop) }()
	t.Cleanup(func() {
		close(stop)
		if err := <-done; err != nil {
			t.Errorf("egress worker serve: %v", err)
		}
	})
	time.Sleep(10 * time.Millisecond)
}

func e2ESnapshot(poolID string) config.Snapshot {
	snapshot := config.NewSnapshot(1)
	snapshot.DefaultTimeoutMs = 2000
	snapshot.MaxTimeoutMs = 5000
	snapshot.ExecutorPools = []config.ExecutorPool{{ID: poolID, ExecutorType: errorCategoryEgress, Enabled: true}}
	snapshot.RoutingRules = []config.RoutingRule{{ID: "e2e-route", Enabled: true, TargetPoolID: poolID}}
	snapshot.DestinationRules = []config.DestinationRule{{
		ID: "allow-loopback", RuleType: destinationRuleTypeCIDR, Action: destinationRuleActionAllowOverride,
		Enabled: true, RawPattern: "127.0.0.0/8", Normalized: "127.0.0.0/8",
	}}
	return snapshot
}

func e2ECandidate(t *testing.T, poolID, workerID, ingress string) PoolCandidate {
	t.Helper()
	assignSubject, err := egressproto.AssignmentSubject(workerID, workerID+"-session")
	if err != nil {
		t.Fatal(err)
	}
	return PoolCandidate{
		WorkerID: workerID, SessionID: workerID + "-session", AssignSubject: assignSubject,
		ExecutorType: errorCategoryEgress, IngressModes: []string{ingress},
		MaxConcurrency: 1, AvailableCap: 1, ProtocolMinor: 2, SupportedProtocolMinor: 2,
	}
}
