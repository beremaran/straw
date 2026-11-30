package control

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/encoding/protojson"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

type runtimeConfigFixture struct {
	Snapshot struct {
		ConfigVersion  uint64 `json:"config_version"`
		WorkerSettings []struct {
			WorkerID string `json:"worker_id"`
			Enabled  bool   `json:"enabled"`
			Draining bool   `json:"draining"`
		} `json:"worker_settings"`
		ControlJSON json.RawMessage `json:"control_json"`
	} `json:"snapshot"`
	Ack struct {
		WorkerID      string          `json:"worker_id"`
		ConfigVersion uint64          `json:"config_version"`
		Status        string          `json:"status"`
		SDKJSON       json.RawMessage `json:"sdk_json"`
	} `json:"ack"`
}

func readRuntimeConfigFixture(t *testing.T) runtimeConfigFixture {
	t.Helper()
	var fixture runtimeConfigFixture
	data, err := os.ReadFile("../../../proto/conformance/fixtures/v1/runtime_config.json")
	if err != nil {
		t.Fatalf("read runtime config fixture: %v", err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode runtime config fixture: %v", err)
	}

	return fixture
}

// compareJSONDocuments reports whether two JSON documents are equivalent: same keys, values, and
// nesting. Protojson's single-line output inserts unstable whitespace between fields, so the lifecycle
// channel is pinned at document level rather than byte level.
func compareJSONDocuments(t *testing.T, gotRaw []byte, wantRaw json.RawMessage) {
	t.Helper()
	var got, want any
	if err := json.Unmarshal(gotRaw, &got); err != nil {
		t.Fatalf("decode actual JSON: %v", err)
	}
	if err := json.Unmarshal(wantRaw, &want); err != nil {
		t.Fatalf("decode expected JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON document = %s, want %s", gotRaw, wantRaw)
	}
}

// TestPublishCurrentPinsLifecycleSnapshotJSON pins Control's published form of the runtime-config lifecycle
// channel: the actual publish path must emit a protojson document equivalent to the conformance fixture.
func TestPublishCurrentPinsLifecycleSnapshotJSON(t *testing.T) {
	t.Parallel()
	fixture := readRuntimeConfigFixture(t)

	snapshot := adminTestSnapshot()
	snapshot.ConfigVersion = fixture.Snapshot.ConfigVersion
	for _, setting := range fixture.Snapshot.WorkerSettings {
		snapshot.WorkerSettings = append(snapshot.WorkerSettings, config.WorkerSetting{
			WorkerID: setting.WorkerID, Enabled: setting.Enabled, Draining: setting.Draining,
		})
	}

	admin, err := NewAdminService(NewMemoryConfigStore(snapshot), NewConfigCache(snapshot), NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil), NewInFlightRegistry(), nil)
	if err != nil {
		t.Fatal(err)
	}
	messages := capturedRuntimeMessages{}
	admin.publisher = messages
	admin.publishCurrent()

	compareJSONDocuments(t, messages[RuntimeSnapshotSubject], fixture.Snapshot.ControlJSON)
}

// TestRolloutAcksPinLifecycleAckJSON pins the acknowledgement side of the lifecycle channel: Control must
// decode the exact document the SDK publishes, accept only the applied status, and mark the worker applied
// at the acknowledged version.
func TestRolloutAcksPinLifecycleAckJSON(t *testing.T) {
	t.Parallel()
	fixture := readRuntimeConfigFixture(t)

	snapshot := adminTestSnapshot()
	snapshot.ConfigVersion = fixture.Ack.ConfigVersion
	admin, err := NewAdminService(NewMemoryConfigStore(snapshot), NewConfigCache(snapshot), NewDeploymentWorkerRegistry(DefaultWorkerTimings(), nil), NewInFlightRegistry(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.workers.Register(context.Background(), &strawpb.RegisterRequest{
		WorkerId: fixture.Ack.WorkerID, ExecutorType: strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS, MaxConcurrency: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var ack strawpb.RuntimeConfigAck
	if err := protojson.Unmarshal(fixture.Ack.SDKJSON, &ack); err != nil {
		t.Fatalf("fixture ack JSON is not decodable: %v", err)
	}
	if ack.GetWorkerId() != fixture.Ack.WorkerID || ack.GetConfigVersion() != fixture.Ack.ConfigVersion || ack.GetStatus() != sdkegress.RuntimeConfigStatusApplied {
		t.Fatalf("fixture ack decodes to worker %q version %d status %q, want %q / %d / %q",
			ack.GetWorkerId(), ack.GetConfigVersion(), ack.GetStatus(), fixture.Ack.WorkerID, fixture.Ack.ConfigVersion, sdkegress.RuntimeConfigStatusApplied)
	}

	subscriber := &testRolloutSubscriber{}
	if err := admin.SetupRolloutAcks(subscriber); err != nil {
		t.Fatal(err)
	}

	rejected, err := protojson.Marshal(&strawpb.RuntimeConfigAck{
		WorkerId: fixture.Ack.WorkerID, ConfigVersion: fixture.Ack.ConfigVersion, Status: "rejected",
	})
	if err != nil {
		t.Fatal(err)
	}
	subscriber.handler(&nats.Msg{Data: rejected})
	if rollout := admin.Rollout(); len(rollout.Workers) != 1 || rollout.Workers[0].Status != RolloutPending {
		t.Fatalf("rollout after non-applied ack = %+v, want worker pending", rollout)
	}

	subscriber.handler(&nats.Msg{Data: fixture.Ack.SDKJSON})
	rollout := admin.Rollout()
	if rollout.ConfigVersion != fixture.Ack.ConfigVersion || len(rollout.Workers) != 1 || rollout.Workers[0].Status != RolloutApplied {
		t.Fatalf("rollout after pinned ack = %+v, want worker applied at version %d", rollout, fixture.Ack.ConfigVersion)
	}
}
