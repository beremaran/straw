package control

import (
	"bytes"
	"context"
	"net/http/httptest"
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

	tests := []struct {
		name string
		sink func() responseStreamSink
	}{
		{
			name: "decoded response",
			sink: func() responseStreamSink {
				return &decodedResponseSink{dispatcher: dispatcher, result: &dispatchResult{}}
			},
		},
		{
			name: "raw response",
			sink: func() responseStreamSink {
				return &rawResponseSink{w: httptest.NewRecorder()}
			},
		},
		{
			name: "tunnel",
			sink: func() responseStreamSink {
				return &tunnelResponseSink{rw: &bytes.Buffer{}}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := newResponseStreamState(dispatcher, RouteOutcome{}, deadline, "", DispatchInput{}, 0, nil)
			state.sink = tt.sink()
			next := func() {
				_, _ = state.next(ctx, nil, deadlineTimer.C, nil)
			}

			allocations := testing.AllocsPerRun(100, next)
			if allocations > 1 {
				t.Fatalf("next allocated %.2f objects per call, want at most 1 for the pipeline error", allocations)
			}
		})
	}
}
