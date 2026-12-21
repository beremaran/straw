package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestHandlerEmitsSingleLineJSONWithRequiredKeys(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(NewHandler(&buf)).With("service", "control")
	logger.Info("worker discovery subscribed", "request_id", "req-1")

	output := strings.TrimRight(buf.String(), "\n")
	if strings.Contains(output, "\n") {
		t.Fatalf("expected a single JSON line, got multiple: %q", output)
	}

	var record map[string]any

	err := json.Unmarshal([]byte(output), &record)
	if err != nil {
		t.Fatalf("log line is not valid JSON: %v (line: %q)", err, output)
	}

	for _, key := range []string{"service", "timestamp", "level", "msg"} {
		if _, ok := record[key]; !ok {
			t.Errorf("log record missing required key %q: %v", key, record)
		}
	}

	if record["service"] != "control" {
		t.Errorf("service = %v, want control", record["service"])
	}

	if record["request_id"] != "req-1" {
		t.Errorf("request_id = %v, want req-1", record["request_id"])
	}
}

func TestNewTraceIDIsUniqueAndPrefixed(t *testing.T) {
	seen := make(map[string]bool)

	for range 8 {
		id, err := NewTraceID()
		if err != nil {
			t.Fatalf("NewTraceID: %v", err)
		}

		if !strings.HasPrefix(id, "trc_") || len(id) != len("trc_")+32 {
			t.Errorf("trace id = %q, want trc_ followed by 32 hex digits", id)
		}

		if seen[id] {
			t.Errorf("duplicate trace id %q", id)
		}

		seen[id] = true
	}
}

func TestWithIDsBindsBothIDsAndOmitsEmpty(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(NewHandler(&buf)).With("service", "control")
	WithIDs(logger, "req-1", "trc_abc").Info("dispatch started")
	WithIDs(logger, "req-2", "").Info("dispatch started")

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("log lines = %d, want 2: %q", len(lines), buf.String())
	}

	var first, second map[string]any

	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("first line not JSON: %v", err)
	}

	if first["request_id"] != "req-1" || first["trace_id"] != "trc_abc" {
		t.Errorf("first record = %v, want request_id req-1 and trace_id trc_abc", first)
	}

	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatalf("second line not JSON: %v", err)
	}

	if second["request_id"] != "req-2" {
		t.Errorf("second request_id = %v, want req-2", second["request_id"])
	}

	if _, ok := second["trace_id"]; ok {
		t.Errorf("second record carries trace_id %v, want it omitted", second["trace_id"])
	}
}
