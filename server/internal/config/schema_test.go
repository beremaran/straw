package config

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func readConfigFile(t *testing.T, path string) string {
	t.Helper()

	handle, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer func() { _ = handle.Close() }()

	raw, err := io.ReadAll(handle)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(raw)
}

func compileConfigSchema(t *testing.T, schemaPath string) *jsonschema.Schema {
	t.Helper()

	raw := []byte(readConfigFile(t, schemaPath))

	var doc any

	err := json.Unmarshal(raw, &doc)
	if err != nil {
		t.Fatalf("decode schema %s: %v", schemaPath, err)
	}

	compiler := jsonschema.NewCompiler()

	err = compiler.AddResource(schemaPath, doc)
	if err != nil {
		t.Fatalf("add schema resource %s: %v", schemaPath, err)
	}

	schema, err := compiler.Compile(schemaPath)
	if err != nil {
		t.Fatalf("compile schema %s: %v", schemaPath, err)
	}

	return schema
}

func validateConfigJSON(t *testing.T, schema *jsonschema.Schema, raw string) error {
	t.Helper()

	var instance any

	err := json.Unmarshal([]byte(raw), &instance)
	if err != nil {
		t.Fatalf("decode config JSON: %v", err)
	}

	return schema.Validate(instance)
}

func TestConfigSchemasValidateDeployExamples(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		schema string
		files  []string
	}{
		{
			schema: "../../deploy/schemas/control.schema.json",
			files: []string{
				"../../deploy/local/control.json",
				"../../deploy/production/control.json",
			},
		},
		{
			schema: "../../deploy/schemas/egress.schema.json",
			files: []string{
				"../../deploy/local/egress.json",
				"../../deploy/production/egress.json",
				"../../deploy/production/egress.upstream-proxies.example.json",
			},
		},
	} {
		schema := compileConfigSchema(t, tc.schema)
		for _, path := range tc.files {
			t.Run(path, func(t *testing.T) {
				if err := validateConfigJSON(t, schema, readConfigFile(t, path)); err != nil {
					t.Fatalf("schema %s rejects %s: %v", tc.schema, path, err)
				}
			})
		}
	}
}

func TestConfigSchemasRejectCommonMisconfigurations(t *testing.T) {
	t.Parallel()

	control := compileConfigSchema(t, "../../deploy/schemas/control.schema.json")
	for name, raw := range map[string]string{
		"unknown field":   `{"config_version":"v1","control":{"unsupported_legacy_mode":true}}`,
		"bad backend":     `{"config_version":"v1","control":{"runtime_state":{"backend":"postgres"}}}`,
		"bad port":        `{"config_version":"v1","control":{"server":{"api_port":70000}}}`,
		"half-set auth":   `{"config_version":"v1","control":{"nats":{"username_env":"STRAW_NATS_USER"}}}`,
		"wrong version":   `{"config_version":"v2","control":{}}`,
		"missing section": `{"config_version":"v1"}`,
	} {
		if err := validateConfigJSON(t, control, raw); err == nil {
			t.Errorf("control schema accepted %s: %s", name, raw)
		}
	}

	egress := compileConfigSchema(t, "../../deploy/schemas/egress.schema.json")
	for name, doc := range map[string]map[string]any{
		"half-set auth":     {"config_version": "v1", "egress": map[string]any{"nats": map[string]any{"password_env": "ENV_TWO"}}},
		"credentials clash": {"config_version": "v1", "egress": map[string]any{"nats": map[string]any{"user_credentials_file": "creds", "username_env": "ENV_ONE", "password_env": "ENV_TWO"}}},
		"bad ingress mode":  {"config_version": "v1", "egress": map[string]any{"capabilities": map[string]any{"supported_ingress_modes": []string{"websocket"}}}},
		"bad auth type":     {"config_version": "v1", "egress": map[string]any{"upstream_proxies": []any{map[string]any{"id": "p", "endpoint": "http://proxy:8080", "auth": map[string]any{"type": "token"}}}}},
	} {
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("marshal egress test config %s: %v", name, err)
		}

		if err := validateConfigJSON(t, egress, string(raw)); err == nil {
			t.Errorf("egress schema accepted %s: %s", name, raw)
		}
	}
}

func TestConfigSchemasErrorNamesFieldPath(t *testing.T) {
	t.Parallel()

	control := compileConfigSchema(t, "../../deploy/schemas/control.schema.json")
	err := validateConfigJSON(t, control, `{"config_version":"v1","control":{"server":{"api_port":70000}}}`)
	if err == nil || !strings.Contains(err.Error(), "api_port") {
		t.Fatalf("schema validation error = %v, want field path api_port", err)
	}
}
