package egress

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

func TestDecodedExecutionFailureLogsRequestAndTraceIDs(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	conn := newAssignmentFakeConn()
	worker, err := NewWorker(WorkerOptions{Conn: conn, Identity: Identity{WorkerID: sdkTestWorker}, Executor: &scriptedExecutor{result: []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_Error{Error: &strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE, Fact: "dns_lookup_failed"}}}}}, SessionID: sdkTestSession})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}

	req := &strawpb.AssignRequest{Mode: strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP, InitialUploadCreditBytes: 1 << 20, InitialDownloadCreditBytes: 1 << 20}
	env := assignmentEnvelope(req)
	env.TraceId = "trc_abc"
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	worker.runDecodedRequest(ctx, cancel, req, env, framesWith(requestStartFrame(1, "http://example.com/")), "e2c")

	for conn.nextFrame(t).GetError() == nil {
	}

	output := logs.String()
	for _, want := range []string{`"msg":"egress execution failed"`, `"request_id":"sdk_req"`, `"trace_id":"trc_abc"`, `"worker_id":"sdk_worker"`, `"fact":"dns_lookup_failed"`} {
		if !strings.Contains(output, want) {
			t.Errorf("logs missing %s:\n%s", want, output)
		}
	}
}
