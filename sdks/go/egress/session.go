package egress

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

func registerWithRetry(ctx context.Context, conn NATSConn, id Identity, caps Capabilities, backoffMin, backoffMax time.Duration) (string, error) {
	backoff := backoffMin

	for {
		sessionID, err := Register(ctx, conn, id, caps)
		if err == nil {
			return sessionID, nil
		}

		if ctx.Err() != nil {
			return "", fmt.Errorf("register: %w", ctx.Err())
		}

		slog.Warn("registration failed, retrying", "worker_id", id.WorkerID, "backoff", backoff.String(), "error", err)

		select {
		case <-ctx.Done():
			return "", fmt.Errorf("register: %w", ctx.Err())
		case <-time.After(backoff):
		}

		backoff = min(backoff*registerBackoffFactor, backoffMax)
	}
}

func runSession(ctx context.Context, conn NATSConn, id Identity, caps Capabilities, sessionID string, heartbeatInterval time.Duration, ready *atomic.Bool, newAssignmentServer AssignmentFactory) (bool, error) {
	worker, err := newAssignmentServer(sessionID, caps.MaxConcurrency)
	if err != nil {
		return false, err
	}

	if controller, ok := worker.(runtimeController); ok {
		sub, subErr := conn.Subscribe(runtimeSnapshotSubject, func(msg *nats.Msg) {
			snapshot, err := unmarshalRuntimeConfigSnapshot(msg.Data)
			if err != nil {
				return
			}

			draining := false

			for _, setting := range snapshot.GetWorkerSettings() {
				if setting.GetWorkerId() == id.WorkerID {
					draining = setting.GetDraining() || !setting.GetEnabled()

					break
				}
			}

			controller.SetDraining(draining)

			ack, _ := marshalRuntimeConfigAck(id.WorkerID, snapshot.GetConfigVersion())
			_ = conn.Publish(runtimeSnapshotAckSubject, ack)
		})
		if subErr == nil {
			_ = conn.Flush()

			defer func() { _ = sub.Unsubscribe() }()
		}
	}

	stop := make(chan struct{})
	stopServing := sync.OnceFunc(func() { close(stop) })

	serveDone := make(chan error, 1)

	go func() { serveDone <- worker.Serve(stop) }()

	defer func() {
		stopServing()
		<-serveDone
	}()

	return runHeartbeatLoop(ctx, conn, id, sessionID, caps, worker, heartbeatInterval, ready), nil
}
