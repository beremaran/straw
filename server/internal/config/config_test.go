package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadRejectsMaxTimeoutOutsideDurationRange(t *testing.T) {
	t.Parallel()

	maxTimeoutMS := uint64(math.MaxInt64 / int64(time.Millisecond))
	requestTTLMS := maxTimeoutMS + 2
	raw := fmt.Sprintf(`{"config_version":"v1","control":{"request":{"max_timeout_ms":%d},"runtime_state":{"request_ttl_ms":%d}}}`, maxTimeoutMS+1, requestTTLMS)
	_, err := LoadControl(writeConfig(t, raw))
	if err == nil || !strings.Contains(err.Error(), "request.max_timeout_ms") {
		t.Fatalf("LoadControl() error = %v, want request timeout range error", err)
	}
}

func TestLoadAcceptsMaxTimeoutWithinDurationRange(t *testing.T) {
	t.Parallel()

	maxTimeoutMS := uint64(math.MaxInt64 / int64(time.Millisecond))
	requestTTLMS := maxTimeoutMS + 1
	raw := fmt.Sprintf(`{"config_version":"v1","control":{"request":{"max_timeout_ms":%d},"runtime_state":{"request_ttl_ms":%d}}}`, maxTimeoutMS, requestTTLMS)
	cfg, err := LoadControl(writeConfig(t, raw))
	if err != nil || cfg.Request.MaxTimeoutMs != maxTimeoutMS {
		t.Fatalf("LoadControl() = (max timeout %d, error %v), want %d and no error", cfg.Request.MaxTimeoutMs, err, maxTimeoutMS)
	}
}

func TestLoadMinimalControl(t *testing.T) {
	t.Parallel()

	cfg, err := LoadControl(writeConfig(t, `{"config_version":"v1","control":{}}`))
	if err != nil {
		t.Fatalf("LoadControl() error = %v", err)
	}
	if cfg.Server.APIPort != 8080 || cfg.Server.MetricsPort != 9090 || cfg.NATS.Servers[0] != defaultNATSServer ||
		cfg.NATS.ReconnectAttempts != 10 || cfg.NATS.ReconnectWaitMS != 2000 || cfg.NATS.PingIntervalMS != 30000 || cfg.NATS.MaxPingFailures != 3 {
		t.Fatalf("defaults = %+v", cfg)
	}
}

func TestDeploymentConfigsLoad(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		"../../deploy/local/control.json",
		"../../deploy/local/egress.json",
		"../../deploy/production/control.json",
		"../../deploy/production/egress.json",
	} {
		t.Run(path, func(t *testing.T) {
			if strings.HasSuffix(path, "control.json") {
				_, err := LoadControl(path)
				if err != nil {
					t.Fatalf("LoadControl(%q) error = %v", path, err)
				}

				return
			}

			_, err := LoadEgress(path)
			if err != nil {
				t.Fatalf("LoadEgress(%q) error = %v", path, err)
			}
		})
	}
}

func writeConfig(t *testing.T, contents string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(path, []byte(contents), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return path
}
