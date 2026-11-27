// Command egress-worker runs a minimal custom Straw egress worker: it
// connects to NATS, registers with one allowed pool, performs plain outbound
// HTTP requests for decoded-HTTP assignments, and runs until a termination
// signal cancels its context.
package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

// httpExecutor performs a plain outbound HTTP request for each assignment
// and streams the response back as response-start, data, and terminal frames.
type httpExecutor struct {
	client *http.Client
}

func (e httpExecutor) Execute(ctx context.Context, start *strawpb.RequestStart, body []byte, _ uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	req, err := http.NewRequestWithContext(ctx, start.GetMethod(), start.GetUrl(), bytes.NewReader(body))
	if err != nil {
		return terminalError(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, "outbound_request_build_failed")
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return terminalError(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED, "outbound_request_failed")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 0 || resp.StatusCode > 999 {
		return terminalError(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, "invalid_outbound_status")
	}

	headers := make([]*strawpb.Header, 0, len(resp.Header))
	for name, values := range resp.Header {
		for _, value := range values {
			headers = append(headers, &strawpb.Header{Name: name, Value: []byte(value)})
		}
	}

	send(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{
		Status:  uint32(resp.StatusCode),
		Headers: headers,
	}}})

	const dataFrameBytes = 32 << 10

	buf := make([]byte, dataFrameBytes)
	offset := uint64(0)

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			send(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: buf[:n]}}})
			offset += uint64(n)
		}
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				return terminalError(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, "outbound_response_read_failed")
			}
			break
		}
	}

	return []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}}}
}

func terminalError(code strawpb.ErrorCode, fact string) []*strawpb.StreamFrame {
	return []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_Error{Error: &strawpb.ErrorFrame{Code: code, Fact: fact}}}}
}

func main() {
	natsURL := os.Getenv("STRAW_NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	workerID := os.Getenv("STRAW_WORKER_ID")
	if workerID == "" {
		workerID = "example-egress-worker"
	}

	poolID := os.Getenv("STRAW_POOL_ID")
	if poolID == "" {
		poolID = "direct"
	}

	conn, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("connect to NATS: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	identity := egress.Identity{WorkerID: workerID, ExecutorType: "egress"}
	caps := egress.Capabilities{
		AllowedPools:          []*strawpb.RegisterRequest_PoolRef{{PoolId: poolID}},
		MaxConcurrency:        8,
		SoftwareVersion:       "egress-worker-example",
		SupportedIngressModes: []string{"rest"},
	}

	err = egress.Run(ctx, conn, identity, caps, 5*time.Second, nil, func(sessionID string, maxConcurrency uint32) (egress.AssignmentServer, error) {
		return egress.NewWorker(egress.WorkerOptions{
			Conn:           conn,
			Identity:       identity,
			Executor:       httpExecutor{client: &http.Client{}},
			SessionID:      sessionID,
			MaxConcurrency: maxConcurrency,
		})
	})

	stop()
	conn.Close()

	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("egress run: %v", err)
	}
}
