package control

import "testing"

// TestRequestTimeoutResolvesConfigCapAndLegacyFallback pins the S4 contract:
// the per-deployment config MaxTimeoutMs (120s via applyDefaults) is the
// static cap in the control-supported path, while the classic 60s fallback
// applies only when a bare snapshot carries no deployment default.
func TestRequestTimeoutResolvesConfigCapAndLegacyFallback(t *testing.T) {
	tests := []struct {
		name          string
		staticMax     uint64
		deploymentMs  uint64
		wantRemaining uint64
	}{
		{name: "bare snapshot keeps the 60s legacy fallback under the 120s cap", staticMax: 120_000, deploymentMs: 0, wantRemaining: 60_000},
		{name: "deployment default stays under the 120s cap", staticMax: 120_000, deploymentMs: 30_000, wantRemaining: 30_000},
		{name: "deployment default over the 120s cap is capped at the cap", staticMax: 120_000, deploymentMs: 150_000, wantRemaining: 120_000},
		{name: "bare snapshot without static cap keeps the 60s legacy fallback", staticMax: 0, deploymentMs: 0, wantRemaining: 60_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveRequestTimeoutMs(tt.staticMax, tt.deploymentMs); got != tt.wantRemaining {
				t.Fatalf("resolveRequestTimeoutMs(%d, %d) = %d, want %d", tt.staticMax, tt.deploymentMs, got, tt.wantRemaining)
			}
		})
	}
}
