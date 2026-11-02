package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var errConfigAction = errors.New("invalid configuration action")

// WorkerAction is one supported worker lifecycle operation.
type WorkerAction string

// Worker action values accepted by ParseWorkerAction.
const (
	WorkerActionDrain   WorkerAction = "drain"
	WorkerActionUndrain WorkerAction = "undrain"
	WorkerActionDisable WorkerAction = "disable"
	WorkerActionEnable  WorkerAction = "enable"
)

// ParseWorkerAction validates an action received from the admin API.
func ParseWorkerAction(value string) (WorkerAction, error) {
	action := WorkerAction(value)
	switch action {
	case WorkerActionDrain, WorkerActionUndrain, WorkerActionDisable, WorkerActionEnable:
		return action, nil
	default:
		return "", fmt.Errorf("%w: %q", errWorkerAction, value)
	}
}

// ConfigActionKind identifies an auditable configuration activation operation.
type ConfigActionKind string

// Configuration action kinds stored in audit records.
const (
	ConfigActionInitialize ConfigActionKind = "initialize"
	ConfigActionUpdate     ConfigActionKind = "update"
	ConfigActionRollback   ConfigActionKind = "rollback"
	ConfigActionWorker     ConfigActionKind = "worker"
)

// ConfigAction stores audit meaning separately from its persisted string form.
type ConfigAction struct {
	Kind          ConfigActionKind
	ConfigVersion uint64
	WorkerAction  WorkerAction
	WorkerID      string
}

func parseConfigAction(value string) (ConfigAction, error) {
	switch value {
	case string(ConfigActionInitialize):
		return ConfigAction{Kind: ConfigActionInitialize}, nil
	case string(ConfigActionUpdate):
		return ConfigAction{Kind: ConfigActionUpdate}, nil
	}

	if action, ok := parseRollbackAction(value); ok {
		return action, nil
	}

	if action, ok := parseWorkerConfigAction(value); ok {
		return action, nil
	}

	return ConfigAction{}, fmt.Errorf("%w: %q", errConfigAction, value)
}

func parseRollbackAction(value string) (ConfigAction, bool) {
	rawVersion, ok := strings.CutPrefix(value, "rollback_from_")
	if !ok {
		return ConfigAction{}, false
	}

	version, err := strconv.ParseUint(rawVersion, 10, 64)
	if err != nil || version == 0 || strconv.FormatUint(version, 10) != rawVersion {
		return ConfigAction{}, false
	}

	return ConfigAction{Kind: ConfigActionRollback, ConfigVersion: version}, true
}

func parseWorkerConfigAction(value string) (ConfigAction, bool) {
	worker, ok := strings.CutPrefix(value, "worker_")
	if !ok {
		return ConfigAction{}, false
	}

	rawAction, workerID, found := strings.Cut(worker, ":")
	if !found || workerID == "" {
		return ConfigAction{}, false
	}

	action, err := ParseWorkerAction(rawAction)
	if err != nil {
		return ConfigAction{}, false
	}

	return ConfigAction{Kind: ConfigActionWorker, WorkerAction: action, WorkerID: workerID}, true
}

// MarshalJSON writes a ConfigAction as its existing audit string.
func (a ConfigAction) MarshalJSON() ([]byte, error) {
	value, err := a.value()
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode configuration action: %w", err)
	}

	return raw, nil
}

// UnmarshalJSON parses an existing audit string into a ConfigAction.
func (a *ConfigAction) UnmarshalJSON(data []byte) error {
	var value string

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decode configuration action: %w", err)
	}

	parsed, err := parseConfigAction(value)
	if err != nil {
		return err
	}

	*a = parsed

	return nil
}

func (a ConfigAction) value() (string, error) {
	switch a.Kind {
	case ConfigActionInitialize, ConfigActionUpdate:
		return a.simpleValue()
	case ConfigActionRollback:
		return a.rollbackValue()
	case ConfigActionWorker:
		return a.workerValue()
	default:
		return "", errConfigAction
	}
}

func (a ConfigAction) simpleValue() (string, error) {
	if a.ConfigVersion != 0 || a.WorkerAction != "" || a.WorkerID != "" {
		return "", errConfigAction
	}

	return string(a.Kind), nil
}

func (a ConfigAction) rollbackValue() (string, error) {
	if a.ConfigVersion == 0 || a.WorkerAction != "" || a.WorkerID != "" {
		return "", errConfigAction
	}

	return "rollback_from_" + strconv.FormatUint(a.ConfigVersion, 10), nil
}

func (a ConfigAction) workerValue() (string, error) {
	if a.ConfigVersion != 0 || a.WorkerID == "" {
		return "", errConfigAction
	}

	action, err := ParseWorkerAction(string(a.WorkerAction))
	if err != nil {
		return "", err
	}

	return "worker_" + string(action) + ":" + a.WorkerID, nil
}
