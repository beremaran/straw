package control

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/encoding/protojson"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
)

func TestRolloutStatesKeepExistingJSONValues(t *testing.T) {
	t.Parallel()

	status := RolloutStatus{
		ConfigVersion: 2,
		Control:       RolloutApplied,
		Workers:       []WorkerRollout{{WorkerID: sharedTestWorkerID, Status: RolloutPending}},
	}
	raw, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"config_version":2,"control":"applied","workers":[{"worker_id":"` + sharedTestWorkerID + `","status":"pending"}]}`
	if string(raw) != want {
		t.Fatalf("rollout JSON = %s", raw)
	}

	state, err := parseRolloutState("applied")
	if err != nil || state != RolloutApplied {
		t.Fatalf("parse applied rollout = %q, %v", state, err)
	}
	_, err = parseRolloutState("unhealthy")
	if err == nil {
		t.Fatal("unknown rollout state accepted")
	}
}

func TestWorkerLifecycleStopsNewRoutingWithoutCancellingActiveRequests(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	admin, workers := fixture.admin, fixture.workers
	out, err := workers.Register(context.Background(), &strawpb.RegisterRequest{WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 2})
	if err != nil || !out.OK {
		t.Fatalf("register = %+v, %v", out, err)
	}
	_, _ = workers.Heartbeat(context.Background(), &strawpb.HeartbeatRequest{WorkerId: sharedTestWorkerID, SessionId: out.SessionID, Health: strawpb.WorkerHealth_WORKER_HEALTH_READY, AvailableCapacity: 1, ActiveRequests: 1})
	current, _ := fixture.store.Current()
	_, err = admin.SetWorker(current.Revision, sharedTestWorkerID, WorkerActionDrain, "operator")
	if err != nil {
		t.Fatal(err)
	}
	actionRecord, _ := fixture.store.Current()
	wantAction := ConfigAction{Kind: ConfigActionWorker, WorkerAction: WorkerActionDrain, WorkerID: sharedTestWorkerID}
	if actionRecord.Action != wantAction {
		t.Fatalf("worker action = %+v, want %+v", actionRecord.Action, wantAction)
	}
	if got := workers.CandidatesForPool(config.DefaultPoolID); len(got) != 0 {
		t.Fatalf("draining candidates = %+v", got)
	}
	info := workers.Workers()
	if len(info) != 1 || info[0].State != RuntimeDraining || info[0].ActiveRequests != 1 {
		t.Fatalf("worker info = %+v", info)
	}
}

func TestSetupRolloutAcksReadsGeneratedRuntimeConfigAck(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	registered, err := fixture.workers.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 1,
	})
	if err != nil || !registered.OK {
		t.Fatalf("register = %+v, %v", registered, err)
	}

	subscriber := &testRolloutSubscriber{}
	err = fixture.admin.SetupRolloutAcks(subscriber)
	if err != nil {
		t.Fatalf("SetupRolloutAcks() error = %v", err)
	}
	data, err := (protojson.MarshalOptions{UseProtoNames: true}).Marshal(&strawpb.RuntimeConfigAck{
		WorkerId: sharedTestWorkerID, ConfigVersion: 1, AckStatus: strawpb.RuntimeConfigAckStatus_RUNTIME_CONFIG_ACK_STATUS_APPLIED,
	})
	if err != nil {
		t.Fatalf("marshal RuntimeConfigAck: %v", err)
	}
	subscriber.handler(&nats.Msg{Data: data})

	rollout := fixture.admin.Rollout()
	if rollout.ConfigVersion != 1 || len(rollout.Workers) != 1 || rollout.Workers[0].Status != RolloutApplied {
		t.Fatalf("rollout after generated ack = %+v", rollout)
	}
}

func TestRolloutControlFollowsWorkerAcks(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	admin, workers := fixture.admin, fixture.workers

	if rollout := admin.Rollout(); rollout.Control != RolloutApplied {
		t.Fatalf("Rollout() with no workers = %+v, want control applied", rollout)
	}

	registered, err := workers.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: sharedTestWorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 1,
	})
	if err != nil || !registered.OK {
		t.Fatalf("register = %+v, %v", registered, err)
	}

	current, err := fixture.store.Current()
	if err != nil {
		t.Fatalf("Current() error = %v", err)
	}
	next := current.Snapshot.Clone()
	_, err = admin.Update(current.Revision, next, "operator", ConfigAction{Kind: ConfigActionUpdate})
	if err != nil {
		t.Fatal(err)
	}

	rollout := admin.Rollout()
	if rollout.ConfigVersion != 2 || rollout.Control != RolloutPending || len(rollout.Workers) != 1 || rollout.Workers[0].Status != RolloutPending {
		t.Fatalf("Rollout() before ack = %+v, want pending control and worker at version 2", rollout)
	}

	subscriber := &testRolloutSubscriber{}
	if err := admin.SetupRolloutAcks(subscriber); err != nil {
		t.Fatalf("SetupRolloutAcks() error = %v", err)
	}
	data, err := (protojson.MarshalOptions{UseProtoNames: true}).Marshal(&strawpb.RuntimeConfigAck{
		WorkerId: sharedTestWorkerID, ConfigVersion: 2, AckStatus: strawpb.RuntimeConfigAckStatus_RUNTIME_CONFIG_ACK_STATUS_APPLIED,
	})
	if err != nil {
		t.Fatalf("marshal RuntimeConfigAck: %v", err)
	}
	subscriber.handler(&nats.Msg{Data: data})

	if rollout := admin.Rollout(); rollout.Control != RolloutApplied || len(rollout.Workers) != 1 || rollout.Workers[0].Status != RolloutApplied {
		t.Fatalf("Rollout() after ack = %+v, want applied control and worker", rollout)
	}
}

func TestPublishCurrentSeparatesWorkerSnapshotFromControlInvalidation(t *testing.T) {
	t.Parallel()
	fixture := newTestAdmin(t)
	messages := capturedRuntimeMessages{}
	fixture.admin.publisher = messages
	current, err := fixture.store.Current()
	if err != nil {
		t.Fatalf("Current() error = %v", err)
	}
	next := current.Snapshot.Clone()
	next.WorkerSettings = []config.WorkerSetting{{WorkerID: adminRuntimeTestWorkerID, Enabled: false, Draining: true}}
	_, err = fixture.admin.Update(current.Revision, next, "operator", ConfigAction{Kind: ConfigActionUpdate})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	var workerSnapshot strawpb.RuntimeConfigSnapshot
	err = protojson.Unmarshal(messages[RuntimeSnapshotSubject], &workerSnapshot)
	if err != nil {
		t.Fatalf("unmarshal worker snapshot: %v", err)
	}
	if workerSnapshot.GetConfigVersion() != 2 || len(workerSnapshot.GetWorkerSettings()) != 1 {
		t.Fatalf("worker snapshot = %+v", &workerSnapshot)
	}
	setting := workerSnapshot.GetWorkerSettings()[0]
	if setting.GetWorkerId() != adminRuntimeTestWorkerID || setting.GetEnabled() || !setting.GetDraining() {
		t.Fatalf("worker setting = %+v", setting)
	}

	var controlSnapshot config.Snapshot
	err = json.Unmarshal(messages[runtimeConfigInvalidationSubject], &controlSnapshot)
	if err != nil {
		t.Fatalf("unmarshal Control snapshot: %v", err)
	}
	if controlSnapshot.ConfigVersion != 2 || len(controlSnapshot.ExecutorPools) == 0 {
		t.Fatalf("Control snapshot = %+v", controlSnapshot)
	}
}
