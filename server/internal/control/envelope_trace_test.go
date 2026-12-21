package control

import (
	"testing"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

func TestAssignmentAndStreamFrameEnvelopesCarryTraceID(t *testing.T) {
	in := DispatchInput{RequestID: "req-1", TraceID: "trc_abc"}
	deadline := time.UnixMilli(42)

	assign := assignmentEnvelope(in, &strawpb.AssignRequest{}, 1, deadline)
	if got := assign.GetTraceId(); got != "trc_abc" {
		t.Errorf("assign envelope trace_id = %q, want trc_abc", got)
	}

	if got := assign.GetRequestId(); got != "req-1" {
		t.Errorf("assign envelope request_id = %q, want req-1", got)
	}

	stream := streamFrameEnvelope(in, deadline, &strawpb.StreamFrame{})
	if got := stream.GetTraceId(); got != "trc_abc" {
		t.Errorf("stream envelope trace_id = %q, want trc_abc", got)
	}

	if got := stream.GetRequestId(); got != "req-1" {
		t.Errorf("stream envelope request_id = %q, want req-1", got)
	}
}
