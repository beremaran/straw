package control

import (
	"context"
	"testing"
	"time"
)

func TestStreamNextDoesNotAllocateDeadlineTimer(t *testing.T) {
	dispatcher := NewDefaultRequestDispatcher(RequestDispatcherOptions{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	deadline := time.Now().Add(time.Hour)
	deadlineTimer := time.NewTimer(time.Until(deadline))
	defer deadlineTimer.Stop()
	decoded := decodedResponseStreamState{dispatcher: dispatcher, deadline: deadline}
	raw := rawResponseStreamState{dispatcher: dispatcher, deadline: deadline}
	tunnel := tunnelStreamState{dispatcher: dispatcher, deadline: deadline}

	tests := []struct {
		name string
		next func()
	}{
		{
			name: "decoded response",
			next: func() {
				_, _ = decoded.next(ctx, nil, deadlineTimer.C, nil)
			},
		},
		{
			name: "raw response",
			next: func() {
				_, _ = raw.next(ctx, nil, deadlineTimer.C, nil)
			},
		},
		{
			name: "tunnel",
			next: func() {
				_, _ = tunnel.next(ctx, nil, deadlineTimer.C, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allocations := testing.AllocsPerRun(100, tt.next)
			if allocations > 1 {
				t.Fatalf("next allocated %.2f objects per call, want at most 1 for the pipeline error", allocations)
			}
		})
	}
}
