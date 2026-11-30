package egress

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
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

// readRuntimeConfigFixture loads the canonical runtime-config lifecycle conformance fixture from the monorepo
// checkout. Outside the workspace (published module checkout) the fixture is unavailable and tests skip.
func readRuntimeConfigFixture(t *testing.T) runtimeConfigFixture {
	t.Helper()
	var fixture runtimeConfigFixture
	data, err := os.ReadFile("../../../proto/conformance/fixtures/v1/runtime_config.json")
	if err != nil {
		if os.IsNotExist(err) {
			if _, workspaceErr := os.Stat("../../../go.work"); os.IsNotExist(workspaceErr) {
				t.Skip("canonical conformance fixture runtime_config.json is available only in the monorepo checkout")
			}
		}
		t.Fatalf("read runtime config fixture: %v", err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode runtime config fixture: %v", err)
	}

	return fixture
}

// TestRuntimeConfigSnapshotFixtureDecodes pins the snapshot side of the lifecycle channel: the protojson
// document Control publishes must decode through the SDK's real path into the struct the runtime sees.
func TestRuntimeConfigSnapshotFixtureDecodes(t *testing.T) {
	fixture := readRuntimeConfigFixture(t)

	snapshot, err := unmarshalRuntimeConfigSnapshot(fixture.Snapshot.ControlJSON)
	if err != nil {
		t.Fatalf("decode pinned snapshot JSON: %v", err)
	}
	if snapshot.GetConfigVersion() != fixture.Snapshot.ConfigVersion {
		t.Fatalf("snapshot config version = %d, want %d", snapshot.GetConfigVersion(), fixture.Snapshot.ConfigVersion)
	}

	settings := snapshot.GetWorkerSettings()
	if len(settings) != len(fixture.Snapshot.WorkerSettings) {
		t.Fatalf("snapshot worker settings = %d, want %d", len(settings), len(fixture.Snapshot.WorkerSettings))
	}
	for i, want := range fixture.Snapshot.WorkerSettings {
		got := settings[i]
		if got.GetWorkerId() != want.WorkerID || got.GetEnabled() != want.Enabled || got.GetDraining() != want.Draining {
			t.Fatalf("worker setting %d = worker %q enabled %t draining %t, want %q / %t / %t",
				i, got.GetWorkerId(), got.GetEnabled(), got.GetDraining(), want.WorkerID, want.Enabled, want.Draining)
		}
	}
}

// TestRuntimeConfigAckFixturePinsSDKMarshal pins the acknowledgement side of the lifecycle channel: the
// fixture's status must be the SDK's canonical applied status, and the document the SDK publishes must be
// JSON-equivalent to the fixture (protojson's single-line output carries unstable whitespace, so pinning is
// at document level).
func TestRuntimeConfigAckFixturePinsSDKMarshal(t *testing.T) {
	fixture := readRuntimeConfigFixture(t)

	if fixture.Ack.Status != RuntimeConfigStatusApplied {
		t.Fatalf("fixture ack status = %q, want %q", fixture.Ack.Status, RuntimeConfigStatusApplied)
	}

	raw, err := marshalRuntimeConfigAck(fixture.Ack.WorkerID, fixture.Ack.ConfigVersion)
	if err != nil {
		t.Fatalf("marshal pinned acknowledgement: %v", err)
	}
	var got, want any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode published ack JSON: %v", err)
	}
	if err := json.Unmarshal(fixture.Ack.SDKJSON, &want); err != nil {
		t.Fatalf("decode fixture ack JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("published ack JSON = %s, want %s", raw, fixture.Ack.SDKJSON)
	}
}
