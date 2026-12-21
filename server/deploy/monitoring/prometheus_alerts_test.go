package monitoring_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

var knownMetricNames = map[string]bool{
	"straw_active_requests":                 true,
	"straw_assignment_duration_seconds":     true,
	"straw_egress_active_requests":          true,
	"straw_egress_assignments_total":        true,
	"straw_egress_bytes_total":              true,
	"straw_egress_concurrency_limit":        true,
	"straw_egress_nats_errors_total":        true,
	"straw_egress_ready":                    true,
	"straw_egress_request_duration_seconds": true,
	"straw_egress_sessions_active":          true,
	"straw_egress_upstream_errors_total":    true,
	"straw_nats_errors_total":               true,
	"straw_nats_request_duration_seconds":   true,
	"straw_receipt_assignments_total":       true,
	"straw_receipt_parts_uploaded_total":    true,
	"straw_receipts_consumed_total":         true,
	"straw_receipts_created_total":          true,
	"straw_receipts_expired_total":          true,
	"straw_receipts_rejected_total":         true,
	"straw_receipts_verified_total":         true,
	"straw_request_duration_seconds":        true,
	"straw_requests_total":                  true,
	"straw_routing_duration_seconds":        true,
	"straw_worker_heartbeat_age_seconds":    true,
	"straw_workers_available":               true,
	"straw_worker_sessions":                 true,
}

type alertRule struct {
	Alert       string            `yaml:"alert"`
	Expr        string            `yaml:"expr"`
	For         string            `yaml:"for"`
	Labels      map[string]string `yaml:"labels"`
	Annotations map[string]string `yaml:"annotations"`
}

type alertGroup struct {
	Name  string      `yaml:"name"`
	Rules []alertRule `yaml:"rules"`
}

func TestPrometheusAlertsReferenceRealMetrics(t *testing.T) {
	raw, err := os.ReadFile("prometheus-alerts.yml")
	if err != nil {
		t.Fatalf("read alerts: %v", err)
	}

	var file struct {
		Groups []alertGroup `yaml:"groups"`
	}
	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatalf("parse alerts YAML: %v", err)
	}

	if len(file.Groups) == 0 {
		t.Fatal("alert file has no groups")
	}

	metricRef := regexp.MustCompile(`\bstraw_[a-z0-9_]+\b`)
	seenAlerts := make(map[string]bool)
	var exprs []string

	for _, group := range file.Groups {
		if strings.Contains(group.Name, "example") {
			t.Errorf("group %q is still marked as an example", group.Name)
		}

		for _, rule := range group.Rules {
			if rule.Alert == "" || rule.Expr == "" || rule.For == "" || rule.Labels["severity"] == "" || rule.Annotations["summary"] == "" {
				t.Errorf("rule %+v is missing alert, expr, for, severity, or summary", rule)
			}

			if seenAlerts[rule.Alert] {
				t.Errorf("duplicate alert %q", rule.Alert)
			}

			seenAlerts[rule.Alert] = true
			exprs = append(exprs, rule.Expr)

			for _, name := range metricRef.FindAllString(rule.Expr, -1) {
				base := strings.TrimSuffix(name, "_bucket")
				base = strings.TrimSuffix(base, "_sum")
				base = strings.TrimSuffix(base, "_count")
				if !knownMetricNames[base] {
					t.Errorf("alert %q references unknown metric %q", rule.Alert, name)
				}
			}
		}
	}

	joined := strings.Join(exprs, "\n")
	for _, want := range []string{
		`error_code="assignment_timeout"`,
		`error_code="destination_denied"`,
		`code="destination_denied"`,
		"straw_worker_heartbeat_age_seconds",
		"decrease(straw_worker_sessions",
		"straw_receipts_rejected_total",
		"straw_egress_active_requests / straw_egress_concurrency_limit",
		"straw_egress_upstream_errors_total",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("alerts do not cover %q", want)
		}
	}
}
