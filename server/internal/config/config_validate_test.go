package config

import (
	"errors"
	"strings"
	"testing"
)

func TestLoadRejectsBadObjectStorageBackendNamingField(t *testing.T) {
	t.Parallel()

	_, err := LoadControl(writeConfig(t, `{"config_version":"v1","control":{"object_storage":{"enabled":true,"backend":"postgres"}}}`))
	if !errors.Is(err, errInvalidObjectStorage) || !strings.Contains(err.Error(), "object_storage.backend") {
		t.Fatalf("LoadControl() error = %v, want object_storage.backend error", err)
	}
}

func TestLoadRejectsMissingObjectStorageFieldsNamingField(t *testing.T) {
	t.Parallel()

	for name, raw := range map[string]string{
		"s3 endpoint": `{"config_version":"v1","control":{"object_storage":{"enabled":true,"backend":"s3","bucket":"receipts"}}}`,
		"s3 bucket":   `{"config_version":"v1","control":{"object_storage":{"enabled":true,"backend":"s3","endpoint":"https://s3.example"}}}`,
	} {
		_, err := LoadControl(writeConfig(t, raw))
		if !errors.Is(err, errInvalidObjectStorage) {
			t.Errorf("%s: LoadControl() error = %v, want errInvalidObjectStorage", name, err)
		}
	}
}

func TestLoadRejectsBadRuntimeStateBackendNamingField(t *testing.T) {
	t.Parallel()

	_, err := LoadControl(writeConfig(t, `{"config_version":"v1","control":{"runtime_state":{"backend":"postgres"}}}`))
	if !errors.Is(err, errInvalidRuntimeState) || !strings.Contains(err.Error(), "runtime_state.backend") {
		t.Fatalf("LoadControl() error = %v, want runtime_state.backend error", err)
	}
}

func TestLoadRejectsHalfSetNATSAuthNamingField(t *testing.T) {
	t.Parallel()

	_, err := LoadControl(writeConfig(t, `{"config_version":"v1","control":{"nats":{"username_env":"ENV_ONE"}}}`))
	if err == nil || !strings.Contains(err.Error(), "nats.username_env and nats.password_env") {
		t.Errorf("control username only: error = %v, want nats.username_env and nats.password_env error", err)
	}

	_, err = LoadEgress(writeConfig(t, `{"config_version":"v1","egress":{"nats":{"password_env":"ENV_TWO"}}}`))
	if err == nil || !strings.Contains(err.Error(), "nats.username_env and nats.password_env") {
		t.Errorf("egress password only: error = %v, want nats.username_env and nats.password_env error", err)
	}
}

func TestLoadRejectsCredentialsFileCombinedWithEnvAuth(t *testing.T) {
	t.Parallel()

	_, err := LoadEgress(writeConfig(t, `{"config_version":"v1","egress":{"nats":{"user_credentials_file":"creds","username_env":"ENV_ONE","password_env":"ENV_TWO"}}}`))
	if err == nil || !strings.Contains(err.Error(), "nats.user_credentials_file") {
		t.Fatalf("LoadEgress() error = %v, want nats.user_credentials_file error", err)
	}
}

func TestLoadRejectsNegativeNATSTuningNamingField(t *testing.T) {
	t.Parallel()

	_, err := LoadEgress(writeConfig(t, `{"config_version":"v1","egress":{"nats":{"reconnect_wait_ms":-1}}}`))
	if err == nil || !strings.Contains(err.Error(), "nats.reconnect_wait_ms") {
		t.Fatalf("LoadEgress() error = %v, want nats.reconnect_wait_ms error", err)
	}
}

func TestPrepareSnapshotRejectsBadCIDRNamingField(t *testing.T) {
	t.Parallel()

	s := validRuntimeSnapshot()
	s.DestinationRules = []DestinationRule{{ID: "bad-cidr", RuleType: destinationRuleTypeCIDR, Action: destinationRuleActionDeny, RawPattern: "not-a-cidr"}}
	_, err := PrepareSnapshot(s)
	if !errors.Is(err, ErrInvalidSnapshot) || !strings.Contains(err.Error(), `destination rule "bad-cidr"`) || !strings.Contains(err.Error(), "raw_pattern") {
		t.Fatalf("PrepareSnapshot() error = %v, want destination rule bad-cidr raw_pattern error", err)
	}
}
