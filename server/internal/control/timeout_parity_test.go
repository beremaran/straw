package control

import "testing"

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
