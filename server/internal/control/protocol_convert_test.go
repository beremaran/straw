package control

import (
	"testing"
	"time"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestRequestDeadlineUsesRequestDeploymentAndBuiltInTimeouts(t *testing.T) {
	tests := []struct {
		name          string
		maxTimeoutMs  uint64
		defaultMs     uint64
		requestMs     uint64
		wantRemaining time.Duration
	}{
		{name: "built-in default", wantRemaining: 60 * time.Second},
		{name: "deployment default", defaultMs: 30_000, wantRemaining: 30 * time.Second},
		{name: "deployment default capped by static maximum", maxTimeoutMs: 10_000, defaultMs: 30_000, wantRemaining: 10 * time.Second},
		{name: "request timeout", maxTimeoutMs: 10_000, defaultMs: 30_000, requestMs: 5_000, wantRemaining: 5 * time.Second},
		{name: "request timeout exceeds duration range", requestMs: ^uint64(0), wantRemaining: time.Duration(1<<63 - 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dispatcher := NewDefaultRequestDispatcher(RequestDispatcherOptions{MaxTimeoutMs: tt.maxTimeoutMs})
			deadline := dispatcher.deadline(&ValidatedRequest{TimeoutMs: tt.requestMs}, &cachedSnapshot{config: config.Snapshot{DefaultTimeoutMs: tt.defaultMs}})
			remaining := time.Until(deadline)
			if remaining > tt.wantRemaining || remaining < tt.wantRemaining-time.Second {
				t.Fatalf("request deadline has %s remaining, want %s", remaining, tt.wantRemaining)
			}
		})
	}
}
