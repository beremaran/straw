package control

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestConfigActionKeepsAuditJSONAndStructuredMeaning(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		action ConfigAction
		value  string
	}{
		{name: "initialize", action: ConfigAction{Kind: ConfigActionInitialize}, value: "initialize"},
		{name: "update", action: ConfigAction{Kind: ConfigActionUpdate}, value: "update"},
		{name: "rollback", action: ConfigAction{Kind: ConfigActionRollback, ConfigVersion: 42}, value: "rollback_from_42"},
		{name: "worker", action: ConfigAction{Kind: ConfigActionWorker, WorkerAction: WorkerActionDrain, WorkerID: sharedTestWorkerID}, value: "worker_drain:" + sharedTestWorkerID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			raw, err := json.Marshal(ConfigRecord{Action: tt.action})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), `"action":"`+tt.value+`"`) {
				t.Fatalf("audit JSON = %s, want action %q", raw, tt.value)
			}

			var decoded ConfigRecord
			err = json.Unmarshal(raw, &decoded)
			if err != nil {
				t.Fatal(err)
			}
			if decoded.Action != tt.action {
				t.Fatalf("decoded action = %+v, want %+v", decoded.Action, tt.action)
			}
		})
	}
}

func TestConfigActionRejectsUnknownAuditValues(t *testing.T) {
	t.Parallel()
	var record ConfigRecord
	raw, err := json.Marshal(map[string]string{"action": "worker_restart:" + sharedTestWorkerID})
	if err != nil {
		t.Fatal(err)
	}
	err = json.Unmarshal(raw, &record)
	if err == nil {
		t.Fatal("unknown worker action decoded")
	}
	_, err = json.Marshal(ConfigRecord{Action: ConfigAction{Kind: ConfigActionWorker, WorkerID: sharedTestWorkerID}})
	if err == nil {
		t.Fatal("incomplete worker action encoded")
	}
}
